from pydantic import BaseModel
from typing import Any
from dataclasses import fields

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

def dict_to_dataclass[T](cls: type[T], d: dict[str, Any]) -> T:
    names = {f.name for f in fields(cls)}
    return cls(**{k: v for k, v in d.items() if k in names})
