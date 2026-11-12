from contextlib import asynccontextmanager
from fastapi import FastAPI, HTTPException, status, Depends
from fastapi.security import HTTPBearer, HTTPAuthorizationCredentials
import db
import utils
from models import *
import jwt


@asynccontextmanager
async def lifespan(app: FastAPI):
    await db.pool.open()
    yield
    await db.pool.close()


app = FastAPI(lifespan=lifespan)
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
async def signup(info: NewAccountInfo):
    try:
        id = await db.create_user(info.username, info.email, utils.hash_password(info.password))
        token = utils.create_token(id)

        if not utils.verify_username(info.username):
            raise HTTPException(
                status_code=status.HTTP_422_UNPROCESSABLE_CONTENT, 
                detail='Invalid username'
            )

        if not utils.verify_email(info.email):
            raise HTTPException(
                status_code=status.HTTP_422_UNPROCESSABLE_CONTENT,
                detail='Invalid email'
            )

        if not utils.verify_password(info.password):
            raise HTTPException(
                status_code=status.HTTP_422_UNPROCESSABLE_CONTENT,
                detail='Invalid password'
            )
    
    except db.UserAlreadyExists:
        raise HTTPException(
            status_code=status.HTTP_409_CONFLICT,
            detail="Username or email already taken",
        )

    return {
        'user_id': id,
        'token': token
    }


# return token and user id.
@app.post('/login')
async def login(info: LoginInfo):
    password_hash = utils.hash_password(info.password)
    user_id = await db.fetch_user_for_login(info.username, password_hash)
    if user_id == None:
        raise HTTPException(
            status_code=status.HTTP_404_NOT_FOUND,
            detail='User not found'
        )

    token = utils.create_token(user_id)
    return {
        'user_id': id,
        'token': token
    }


@app.patch('/update-login-info')
async def update_login_info(info: UpdateLoginInfo, user_id: int = Depends(get_current_user_from_token)):
    id = await db.update_user(
        user_id, 
        info.username, 
        info.email,
        None if info.password is None else utils.hash_password(info.password)
    )

    if id is None:
        raise HTTPException(
            status_code=status.HTTP_404_NOT_FOUND,
            detail='User not found'
        )

    token = utils.create_token(user_id)
    return {
        'user_id': id,
        'token': token
    }
