from contextlib import asynccontextmanager
from fastapi import FastAPI, HTTPException, status, Depends
from fastapi.middleware.cors import CORSMiddleware
from fastapi.security import HTTPBearer, HTTPAuthorizationCredentials
from fastapi.sse import EventSourceResponse, ServerSentEvent
import db
import utils
from models import *
import jwt
from psycopg.errors import ForeignKeyViolation
import pubsub


@asynccontextmanager
async def lifespan(app: FastAPI):
    await db.pool.open()
    yield
    await db.pool.close()


app = FastAPI(lifespan=lifespan)
app.add_middleware(
    CORSMiddleware,
    allow_origins=['*'],
    allow_methods=['*'],
    allow_headers=['*'],
)

postsPubSub = pubsub.PostPubSub()
commentsPubSub = pubsub.CommentPubSub()
singlePostSubSub = pubsub.SinglePostPubSub()

bearer = HTTPBearer()
async def get_current_user_from_token(creds: HTTPAuthorizationCredentials = Depends(bearer)):
    try:
        user_id, iat = utils.decode_token(creds.credentials)
    except jwt.ExpiredSignatureError:
        raise HTTPException(status.HTTP_401_UNAUTHORIZED, 'Token expired')
    except jwt.InvalidTokenError:
        raise HTTPException(status.HTTP_401_UNAUTHORIZED, 'Invalid token')

    user = await db.fetch_user(user_id)
    if user is None:
        raise HTTPException(status.HTTP_401_UNAUTHORIZED, 'User not found')

    # iat only has whole seconds, so drop microseconds from updated_at.
    # otherwise a token made right after signup/update would look older than the update.
    if user['updated_at'].replace(microsecond=0) > iat:
        raise HTTPException(status.HTTP_401_UNAUTHORIZED, 'Token revoked')

    return user_id



@app.post('/signup')
async def signup(info: NewAccountInfo) -> dict:
    try:
        utils.verify_info(info.username, info.email, info.password)
        
        user = await db.create_user(info.username, info.email, utils.hash_password(info.password))
        token = utils.create_token(user['id'])
    
    except db.UserAlreadyExists:
        raise HTTPException(
            status_code=status.HTTP_409_CONFLICT,
            detail="Username or email already taken",
        )

    return {
        **user,
        'token': token
    }


# return token and user id.
@app.post('/login')
async def login(info: LoginInfo) -> dict:
    password_hash = utils.hash_password(info.password)
    user = await db.fetch_user_for_login(info.username, password_hash)
    if user == None:
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail='Invalid username or password'
        )

    token = utils.create_token(user['id'])
    return {
        **user,
        'token': token
    }

# gets the full user 
@app.get('/refresh-token')
async def refresh_token(user_id: int = Depends(get_current_user_from_token)):
    data = await db.fetch_user(user_id)
    return data


@app.patch('/update-login-info')
async def update_login_info(info: UpdateLoginInfo, user_id: int = Depends(get_current_user_from_token)) -> dict:
    try:
        utils.verify_info(info.username, info.email, info.password)
        
        user = await db.update_user(
            user_id, 
            info.username, 
            info.email,
            None if info.password is None else utils.hash_password(info.password)
        )

        if user is None:
            raise HTTPException(
                status_code=status.HTTP_404_NOT_FOUND,
                detail='User not found'
            )

        token = utils.create_token(user_id)
        return {
            **user,
            'token': token
        }

    except db.UserAlreadyExists:
        raise HTTPException(
            status_code=status.HTTP_409_CONFLICT,
            detail='Username or email already taken'
        )




@app.get('/topics')
async def get_topics(user_id: int = Depends(get_current_user_from_token)) -> list[dict]:
    return await db.get_all_topics()




@app.get('/my-posts/cursor')
async def cursor_get_posts(order: Literal['asc', 'desc'] = 'desc', cursor: int | None = None, user_id=Depends(get_current_user_from_token)):
    return await db.cursor_get_posts(user_id, order, cursor)


@app.get('/posts/{topic_id}')
async def get_posts(topic_id: int, page: int | None = None, user_id: int = Depends(get_current_user_from_token)) -> dict:
    return await db.get_posts(topic_id, page)


# singular path: /posts/{id} is already get_posts by topic_id.
@app.get('/post/{post_id}')
async def get_post(post_id: int, user_id: int = Depends(get_current_user_from_token)) -> dict:
    post = await db.get_post(post_id)
    if post is None:
        raise HTTPException(status.HTTP_404_NOT_FOUND, 'Post not found')
    return post


@app.post('/posts')
async def create_post(info: CreatePostInfo, user_id: int = Depends(get_current_user_from_token)) -> dict:
    res = await db.create_post(info.topic_id, user_id, info.content)
    
    post = dict_to_dataclass(pubsub.Post, res['post'])
    postsPubSub.pub((res['topic_id'], res['page']), post)
    
    return res


@app.patch('/posts')
async def update_post(info: UpdatePostInfo, user_id: int = Depends(get_current_user_from_token)) -> dict:
    res = await db.update_post(info.post_id, user_id, info.content)
    if res is None:
        raise HTTPException(status.HTTP_404_NOT_FOUND, 'Post not found')

    post = dict_to_dataclass(pubsub.Post, res['post'])
    postsPubSub.pub((res['topic_id'], res['page']), post)
    singlePostSubSub.pub(post.id, post)
    
    return res


@app.get('/posts/{topic_id}/stream', response_class=EventSourceResponse)
async def stream_post_updates(topic_id: int, page: int, user_id = Depends(get_current_user_from_token)):
    with postsPubSub.sub((topic_id, page)) as q:
        while True:
            update = await q.get()
            
            if update is pubsub.RESYNC:
                event = 'resync'
            else:
                event = 'update'

            yield ServerSentEvent(data=update, event=event)




# parent_comment_id None means top-level comments.
@app.get('/comments/{post_id}')
async def get_comments(post_id: int, parent_comment_id: int | None = None, page: int | None = None, user_id: int = Depends(get_current_user_from_token)) -> dict:
    return await db.get_comments(post_id, parent_comment_id, page)


# parent_comment_id None means top-level comments.
@app.get('/comments/{post_id}/stream', response_class=EventSourceResponse)
async def stream_comment_updates(post_id: int, page: int, parent_comment_id: int | None = None, user_id: int = Depends(get_current_user_from_token)):
    with commentsPubSub.sub((post_id, parent_comment_id, page)) as q:
        while True:
            update = await q.get()

            if update is pubsub.RESYNC:
                event = 'resync'
            else:
                event = 'update'

            yield ServerSentEvent(data=update, event=event)

@app.get('/comments-post/{post_id}/stream', response_class=EventSourceResponse)
async def stream_comment_post_updates(post_id: int, user_id: int = Depends(get_current_user_from_token)):
    with singlePostSubSub.sub(post_id) as q:
        while True:
            update = await q.get()

            if update is pubsub.RESYNC:
                event = 'resync'
            else:
                event = 'update'

            yield ServerSentEvent(data=update, event=event)


@app.post('/comments')
async def create_comment(info: CreateCommentInfo, user_id: int = Depends(get_current_user_from_token)) -> dict:
    try:
        res = await db.create_comment(info.post_id, info.parent_comment_id, user_id, info.content)
    except ForeignKeyViolation:
        raise HTTPException(status.HTTP_404_NOT_FOUND, 'Post or parent comment not found')
    
    comment = res['comment']
    post_id = res['post_id']
    parent_comment_id = res['parent_comment_id']
    page = res['page']
    commentsPubSub.pub((post_id, parent_comment_id, page), dict_to_dataclass(pubsub.Comment, comment))

    return res


@app.patch('/comments')
async def update_comment(info:UpdateCommentInfo, user_id: int = Depends(get_current_user_from_token)) -> dict:
    res = await db.update_comment(info.comment_id, user_id, info.content)
    if res is None:
        raise HTTPException(status.HTTP_404_NOT_FOUND, 'Comment not found')

    comment = res['comment']
    post_id = res['post_id']
    parent_comment_id = res['parent_comment_id']
    page = res['page']
    commentsPubSub.pub((post_id, parent_comment_id, page), dict_to_dataclass(pubsub.Comment, comment))
    
    return res
