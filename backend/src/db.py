import os

from psycopg.errors import UniqueViolation
from psycopg.rows import dict_row
from psycopg_pool import AsyncConnectionPool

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
async def create_user(username: str, email: str, password_hash: str) -> int:
    async with pool.connection() as conn:
        try:
            cur = await conn.execute(
                "INSERT INTO users (username, email, password_hash) VALUES (%s, %s, %s) RETURNING id",
                (username, email, password_hash)
            )
        
        except UniqueViolation as e:
            raise UserAlreadyExists() from e

        row = await cur.fetchone()
        return row['id']


# returns the user id or None if the user does not exist
async def update_user(id: int, username: str | None, email: str | None, password_hash: str | None) -> int | None:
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
                RETURNING id
                """,
                (username, email, password_hash, id)
            )
        
        except UniqueViolation as e:
            raise UserAlreadyExists() from e
        
        row = await cur.fetchone()
        return None if row is None else row['id']


async def fetch_user(user_id: int) -> dict | None:
    async with pool.connection() as conn:
        cur = await conn.execute("SELECT * FROM users WHERE id = %s", (user_id,))
        return await cur.fetchone()


async def fetch_user_for_login(username: str, password: str) -> int | None:
    password_hash = password
    async with pool.connection() as conn:
        cur = await conn.execute(
            'SELECT id FROM users WHERE username = %s AND AND password_hash = %S',
            (username, password_hash)
        )
        row = await cur.fetchone()
        return None if row is None else row['id']


