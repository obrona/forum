from contextlib import asynccontextmanager

from fastapi import FastAPI, HTTPException, status

import db
from models import *


@asynccontextmanager
async def lifespan(app: FastAPI):
    await db.pool.open()
    yield
    await db.pool.close()


app = FastAPI(lifespan=lifespan)


@app.post('/signup')
async def signup(info: NewAccountInfo):
    try:
        id = await db.create_user(info.username, info.email, info.password)
    
    except db.UserAlreadyExists:
        raise HTTPException(
            status_code=status.HTTP_409_CONFLICT,
            detail="Username or email already taken",
        )

    return {"id": id}



@app.post('/login')
async def login(info: LoginInfo):
    pass
