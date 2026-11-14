from contextlib import asynccontextmanager
from fastapi import FastAPI, HTTPException, status, Depends
from fastapi.middleware.cors import CORSMiddleware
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
app.add_middleware(
    CORSMiddleware,
    allow_origins=['*'],
    allow_methods=['*'],
    allow_headers=['*'],
)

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
async def login(info: LoginInfo):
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
async def update_login_info(info: UpdateLoginInfo, user_id: int = Depends(get_current_user_from_token)):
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