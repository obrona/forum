import os

from psycopg.errors import UniqueViolation
from psycopg.rows import dict_row
from psycopg_pool import AsyncConnectionPool

import math

from typing import Literal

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
            'posts': await cur.fetchall()
        }



# returns a single post (same fields as the posts in get_posts), or None if it doesn't exist.
async def get_post(post_id: int) -> dict | None:
    async with pool.connection() as conn:
        cur = await conn.execute(
            '''
            SELECT p.id, p.content, p.user_id, p.updated_at, u.username
            FROM posts p
            JOIN users u
            ON  p.user_id = u.id
            WHERE p.id = %s
            ''',
            (post_id,)
        )
        return await cur.fetchone()


# returns what page you are on, which is also the max number of pages.
# returns {topic_id, page, post}. the new post is the last one, so page is also the max number of pages.
# post has the same fields as the posts in get_posts.
async def create_post(topic_id: int, user_id: int, content: str) -> dict:
    async with pool.connection() as conn:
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

        cur = await conn.execute('SELECT COUNT(*) as n FROM posts WHERE topic_id = %s AND id <= %s', (topic_id, post['id']))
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


type SortOrder = Literal['asc', 'desc']

CURSOR_POST_PER_PAGE = 20

# Keyset pagination over a user's posts, ordered by post id.
# cursor is the id of the last post the client has seen (None = start from the beginning/end).
# returns {posts, next_cursor}; next_cursor is None when there are no more posts.
async def cursor_get_posts(user_id: int, order: SortOrder = 'desc', cursor: int | None = None) -> dict:
    # Only these fixed strings are interpolated into the SQL; all values go through params.
    if order == 'asc':
        direction, cmp = 'ASC', '>'
    else:
        direction, cmp = 'DESC', '<'

    cursor_clause = f'AND p.id {cmp} %s' if cursor is not None else ''
    params = (user_id, *(() if cursor is None else (cursor,)), CURSOR_POST_PER_PAGE + 1)

    async with pool.connection() as conn:
        cur = await conn.execute(
            f'''
            SELECT p.id, p.topic_id, t.content AS topic_content, p.content, p.user_id, u.username, p.updated_at
            FROM posts p
            JOIN topics t
            ON p.topic_id = t.id
            JOIN users u
            ON p.user_id = u.id
            WHERE p.user_id = %s {cursor_clause}
            ORDER BY p.id {direction}
            LIMIT %s
            ''',
            params
        )
        rows = await cur.fetchall()

    # We fetched one extra row just to learn whether another page exists.
    has_more = len(rows) > CURSOR_POST_PER_PAGE
    posts = rows[:CURSOR_POST_PER_PAGE]

    return {
        'posts': posts,
        'next_cursor': posts[-1]['id'] if has_more else None,
    }





COMMENTS_PER_PAGE = 10

# parent_comment_id None means top-level comments on the post.
# if page is None then return the last page
async def get_comments(post_id: int, parent_comment_id: int | None, page: int | None = None) -> dict:
    if parent_comment_id is None:
        cond = 'c.parent_comment_id IS NULL'
        params = ()
    else:
        cond = 'c.parent_comment_id = %s'
        params = (parent_comment_id,)

    async with pool.connection() as conn:
        cur = await conn.execute(
            f'''
            SELECT COUNT(*) as n
            FROM comments as c
            WHERE c.post_id = %s AND {cond}
            ''',
            (post_id, *params)
        )

        total_comments = (await cur.fetchone())['n']
        total_pages = max(1, math.ceil(total_comments / COMMENTS_PER_PAGE))
        page = total_pages if page is None else max(1, min(page, total_pages))

        cur = await conn.execute(
            f'''
            SELECT c.id, c.post_id, c.parent_comment_id, c.content, c.user_id, c.updated_at, u.username
            FROM comments c
            JOIN users u
            ON c.user_id = u.id
            WHERE c.post_id = %s AND {cond}
            ORDER BY c.id
            OFFSET %s
            LIMIT %s
            ''',
            (post_id, *params, (page - 1) * COMMENTS_PER_PAGE, COMMENTS_PER_PAGE)
        )

        return {
            'page': page,
            'total_pages': total_pages,
            'comments': await cur.fetchall()
        }


async def create_comment(post_id: int, parent_comment_id: int | None, user_id: int, content: str) -> dict:
    async with pool.connection() as conn:
        cur = await conn.execute(
            '''
            With c as (
                INSERT INTO comments (post_id, parent_comment_id, user_id, content) VALUES (%s, %s, %s, %s)
                RETURNING id, post_id, parent_comment_id, content, user_id, updated_at
            )
            SELECT c.id, c.post_id, c.parent_comment_id, c.content, c.user_id, c.updated_at, u.username
            FROM c 
            JOIN users u
            ON c.user_id = u.id
            ''',
            (post_id, parent_comment_id, user_id, content)
        )

        comment = await cur.fetchone() 
        my_id = comment['id']

        if parent_comment_id is None:
            cond = 'c.parent_comment_id IS NULL'
            params = ()
        else:
            cond = 'c.parent_comment_id = %s'
            params = (parent_comment_id,)

        cur = await conn.execute(
            f'''
            SELECT COUNT(*) as n
            FROM comments c
            WHERE c.post_id = %s AND {cond} AND c.id <= %s
            ''',
            (post_id, *params, my_id)
        )
        page = math.ceil((await cur.fetchone())['n'] / COMMENTS_PER_PAGE)

        return {
            'post_id': post_id,
            'parent_comment_id': parent_comment_id,
            'page': page,
            'comment': comment
        }


async def update_comment(comment_id: int, user_id: int, content: str) -> dict | None:
    async with pool.connection() as conn:
        cur = await conn.execute(
            '''
            WITH c AS (
                UPDATE comments SET
                    content = %s,
                    updated_at = now()
                WHERE id = %s AND user_id = %s
                RETURNING id, post_id, parent_comment_id, content, user_id, updated_at
            ) 
            SELECT c.id, c.post_id, c.parent_comment_id, c.content, c.user_id, c.updated_at, u.username
            FROM c
            JOIN users u
            ON c.user_id = u.id
            ''',
            (content, comment_id, user_id)
        )

        comment = await cur.fetchone()
        if comment is None:
            return None
        my_id = comment['id']
        post_id = comment['post_id']
        parent_comment_id = comment['parent_comment_id']

        if parent_comment_id is None:
            cond = 'c.parent_comment_id IS NULL'
            params = ()
        else:
            cond = 'c.parent_comment_id = %s'
            params = (parent_comment_id,)
        

        cur = await conn.execute(
            f'''
            SELECT COUNT(*) as n
            FROM comments c
            WHERE c.post_id = %s AND {cond} AND c.id <= %s
            ''',
            (post_id, *params, my_id)
        )
        page = math.ceil((await cur.fetchone())['n'] / COMMENTS_PER_PAGE)

        return {
            'post_id': post_id,
            'parent_comment_id': parent_comment_id,
            'page': page,
            'comment': comment
        }





