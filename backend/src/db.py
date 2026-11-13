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
async def create_user(username: str, email: str, password_hash: str) -> dict:
    async with pool.connection() as conn:
        try:
            cur = await conn.execute(
                "INSERT INTO users (username, email, password_hash) VALUES (%s, %s, %s) RETURNING id, username, email",
                (username, email, password_hash)
            )
        
        except UniqueViolation as e:
            raise UserAlreadyExists() from e

        row = await cur.fetchone()
        return row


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
        
        row = await cur.fetchone()
        return row


async def fetch_user(user_id: int) -> dict | None:
    async with pool.connection() as conn:
        cur = await conn.execute("SELECT id, username, email, updated_at FROM users WHERE id = %s", (user_id,))
        return await cur.fetchone()


async def fetch_user_for_login(username: str, password: str) -> dict | None:
    password_hash = password
    async with pool.connection() as conn:
        cur = await conn.execute(
            'SELECT id, username, email FROM users WHERE username = %s AND password_hash = %s',
            (username, password_hash)
        )
        row = await cur.fetchone()
        return row


