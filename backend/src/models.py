from pydantic import BaseModel

class NewAccountInfo(BaseModel):
    username: str
    email: str
    password: str


class LoginInfo(BaseModel):
    username: str
    password: str

class UpdateLoginInfo(BaseModel):
    username: str | None = None
    email: str | None = None
    password: str | None = None


class CreatePostInfo(BaseModel):
    content: str
    topic_id: int


class UpdatePostInfo(BaseModel):
    post_id: int
    content: str