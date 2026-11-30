from dataclasses import dataclass
import asyncio
from datetime import datetime
from contextlib import contextmanager

@dataclass
class Post:
    id: int
    content: str
    user_id: int
    updated_at: datetime
    username: str


RESYNC = None


class PostsPubSub:
    def __init__(self):
        self.stores = dict[tuple[int,int], set[asyncio.Queue[Post | None]]]()

    def pub(self, topic_id: int, page: int, post: Post):
        key = (topic_id, page)
        store = self.stores.get(key)
        if store is None:
            return

        for q in store:
            try:
                q.put_nowait(post)
            except asyncio.QueueFull:
                # if there are too many items, send a resync event which tells the frontend to just reload the page
                while True:
                    try:
                        q.get_nowait()
                    except asyncio.QueueEmpty:
                        break
                q.put_nowait(RESYNC)


    @contextmanager
    def sub(self, topic_id: int, page: int):
        key = (topic_id, page)
        if key not in self.stores:
            self.stores[key] = set()
        q = asyncio.Queue[Post | None](maxsize=20)
        self.stores[key].add(q)

        try:
            yield q
        finally:
            self.stores[key].discard(q)
            if len(self.stores[key]) == 0:
                del self.stores[key]



@dataclass
class Comment:
    id: int
    content: str
    user_id: int
    username: str
    updated_at: datetime


class CommentPubSub:
    def __init__(self):
        self.stores = dict[tuple[int, int | None, int], set[asyncio.Queue[Comment | None]]]()

    def pub(self, post_id: int, parent_comment_id: int | None, page: int, comment: Comment):
        key = (post_id, parent_comment_id, page)
        store = self.stores.get(key)
        if store is None:
            return

        for q in store:
            try:
                q.put_nowait(comment)
            
            except asyncio.QueueFull:
                while True:
                    try:
                        q.get_nowait()
                    except asyncio.QueueEmpty:
                        break
                q.put_nowait(RESYNC)

    @contextmanager
    def sub(self, post_id: int, parent_comment_id: int | None, page: int):
        key = (post_id, parent_comment_id, page)
        if key not in self.stores:
            self.stores[key] = set()
        q = asyncio.Queue[Comment | None](maxsize=20)
        self.stores[key].add(q)

        try:
            yield q
        finally:
            self.stores[key].discard(q)
            if len(self.stores[key]) == 0:
                del self.stores[key]

        