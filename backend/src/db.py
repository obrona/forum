import os

from psycopg.errors import UniqueViolation
from psycopg.rows import dict_row
from psycopg_pool import AsyncConnectionPool

import math

DATABASE_URL = os.environ["DATABASE_URL"]

# open=False: the pool is opened in the FastAPI lifespan, not at import time.
# Each function below borrows a connection; leaving the `async with` block
# commits (or rolls back on an exception) and returns it to the pool.
pool = AsyncConnectionPool(
    DATABASE_URL,
    min_size=1,
    max_size=10,
    kwargs={"row_factory": dict_row},  # rows come back as dicts
    open=False,
)


class UserAlreadyExists(Exception):
    pass


# returns user id.
async def create_user(username: str, email: str, password_hash: str) -> dict:
    async with pool.connection() as conn:
        try:
            cur = await conn.execute(
                "INSERT INTO users (username, email, password_hash) VALUES (%s, %s, %s) RETURNING id, username, email",
                (username, email, password_hash)
            )
        
        except UniqueViolation as e:
            raise UserAlreadyExists() from e

        return await cur.fetchone()


# returns the user id or None if the user does not exist
async def update_user(id: int, username: str | None, email: str | None, password_hash: str | None) -> dict:
    async with pool.connection() as conn:
        try:
            cur = await conn.execute(
                """
                UPDATE users SET
                    username      = COALESCE(%s, username),
                    email         = COALESCE(%s, email),
                    password_hash = COALESCE(%s, password_hash),
                    updated_at    = now()
                WHERE id = %s
                RETURNING id, username, email
                """,
                (username, email, password_hash, id)
            )
        
        except UniqueViolation as e:
            raise UserAlreadyExists() from e
        
        return await cur.fetchone()


async def fetch_user(user_id: int) -> dict | None:
    async with pool.connection() as conn:
        cur = await conn.execute("SELECT id, username, email, updated_at FROM users WHERE id = %s", (user_id,))
        return await cur.fetchone()


async def fetch_user_for_login(username: str, password_hash: str) -> dict | None:
    async with pool.connection() as conn:
        cur = await conn.execute(
            'SELECT id, username, email FROM users WHERE username = %s AND password_hash = %s',
            (username, password_hash)
        )
        return await cur.fetchone()


async def get_all_topics() -> list[dict]:
    async with pool.connection() as conn:
        cur = await conn.execute(
            'SELECT id, content from topics'
        )
        return await cur.fetchall()


POSTS_PER_PAGE = 10

# if page is None then return the last page
async def get_posts(topic_id: int, page: int | None = None) -> dict:
    async with pool.connection() as conn:
        cur = await conn.execute(
            'SELECT COUNT(*) as n from posts WHERE topic_id = %s',
            (topic_id,)
        )

        total_posts = (await cur.fetchone())['n']
        total_pages = max(1, math.ceil(total_posts / POSTS_PER_PAGE))
        page = total_pages if page is None else min(max(page, 1), total_pages)

        cur = await conn.execute(
            '''
            SELECT p.id, p.content, p.user_id, p.updated_at, u.username
            FROM posts p
            JOIN users u
            ON  p.user_id = u.id
            WHERE p.topic_id = %s
            ORDER BY p.id ASC
            LIMIT %s OFFSET %s
            ''',
            (topic_id, POSTS_PER_PAGE, (page - 1) * POSTS_PER_PAGE)
        )

        return {
            'page': page,
            'total_pages': total_pages,
            'posts': await cur.fetchall() or []
        }


# returns what page you are on, which is also the max number of pages.
# returns {topic_id, page, post}. the new post is the last one, so page is also the max number of pages.
# post has the same fields as the posts in get_posts.
async def create_post(topic_id: int, user_id: int, content: str) -> dict:
    async with pool.connection() as conn:
        # pool.connection() already runs this block in one transaction.
        await conn.execute('LOCK TABLE posts IN SHARE ROW EXCLUSIVE MODE')
        cur = await conn.execute(
            '''
            WITH p AS (
                INSERT INTO posts (topic_id, user_id, content) VALUES (%s, %s, %s)
                RETURNING id, content, user_id, updated_at
            )
            SELECT p.id, p.content, p.user_id, p.updated_at, u.username
            FROM p
            JOIN users u
            ON p.user_id = u.id
            ''',
            (topic_id, user_id, content)
        )
        post = await cur.fetchone()

        cur = await conn.execute('SELECT COUNT(*) as n FROM posts WHERE topic_id = %s', (topic_id,))
        my_cnt = (await cur.fetchone())['n']

        return {
            'topic_id': topic_id,
            'page': math.ceil(my_cnt / POSTS_PER_PAGE),
            'post': post,
        }


# returns {topic_id, page, post}, or None if the post doesn't exist or isn't owned by user_id.
# post has the same fields as the posts in get_posts.
async def update_post(post_id: int, user_id: int, content: str) -> dict | None:
    async with pool.connection() as conn:
        cur = await conn.execute(
            '''
            WITH p AS (
                UPDATE posts SET
                    content = %s,
                    updated_at = now()
                WHERE id = %s AND user_id = %s
                RETURNING id, topic_id, content, user_id, updated_at
            )
            SELECT p.id, p.topic_id, p.content, p.user_id, p.updated_at, u.username
            FROM p
            JOIN users u
            ON p.user_id = u.id
            ''',
            (content, post_id, user_id)
        )
        post = await cur.fetchone()
        if post is None:
            return None

        topic_id = post.pop('topic_id')
        cur = await conn.execute(
            'SELECT COUNT(*) as n FROM posts WHERE topic_id = %s AND id <= %s',
            (topic_id, post_id)
        )
        cnt = (await cur.fetchone())['n']

        return {
            'topic_id': topic_id,
            'page': math.ceil(cnt / POSTS_PER_PAGE),
            'post': post,
        }


async def get_post_page(topic_id: int, post_id: int) -> int:
    async with pool.connection() as conn:
        cur = await conn.execute(
            '''
            SELECT COUNT(*) as n 
            FROM posts
            WHERE topic_id = %s AND id <= %s
            ''',
            (topic_id, post_id)
        )

        cnt = (await cur.fetchone())['n']
        page = math.ceil(cnt / POSTS_PER_PAGE)
        return page











