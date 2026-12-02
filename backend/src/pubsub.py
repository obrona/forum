from dataclasses import dataclass
import asyncio
from collections.abc import Generator, Hashable
from datetime import datetime
from contextlib import contextmanager


@dataclass
class Post:
    id: int
    content: str
    user_id: int
    updated_at: datetime
    username: str


@dataclass
class Comment:
    id: int
    content: str
    user_id: int
    username: str
    updated_at: datetime


RESYNC = None


class PubSub[K: Hashable, V]:
    def __init__(self, maxsize: int = 20):
        self.maxsize = maxsize
        self.stores = dict[K, set[asyncio.Queue[V | None]]]()

    def pub(self, key: K, value: V):
        store = self.stores.get(key)
        if store is None:
            return

        for q in store:
            try:
                q.put_nowait(value)
            except asyncio.QueueFull:
                # if there are too many items, send a resync event which tells the frontend to just reload the page
                while True:
                    try:
                        q.get_nowait()
                    except asyncio.QueueEmpty:
                        break
                q.put_nowait(RESYNC)

    @contextmanager
    def sub(self, key: K) -> Generator[asyncio.Queue[V | None]]:
        if key not in self.stores:
            self.stores[key] = set()
        q = asyncio.Queue[V | None](maxsize=self.maxsize)
        self.stores[key].add(q)

        try:
            yield q
        finally:
            self.stores[key].discard(q)
            if len(self.stores[key]) == 0:
                del self.stores[key]


# key: (topic_id, page)
PostPubSub = PubSub[tuple[int, int], Post]

# key: (post_id, parent_comment_id, page)
CommentPubSub = PubSub[tuple[int, int | None, int], Comment]

# key: (post_id)
SinglePostPubSub = PubSub[int, Post]
