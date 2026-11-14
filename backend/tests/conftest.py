import os
from collections.abc import AsyncIterator

import pytest

# Wipes tables, so make sure this is never pointed at a real database.
assert os.environ.get("DATABASE_URL", "").endswith("_test"), (
    "run with: uv run --env-file .env.test pytest"
)
os.environ.setdefault("JWT_SECRET_KEY", "test-secret-key-at-least-32-bytes-long")

import db


async def clear_users() -> None:
    async with db.pool.connection() as conn:
        await conn.execute("TRUNCATE users, topics, posts RESTART IDENTITY CASCADE")


# beforeAll / afterAll for the whole test run.
# db.pool is a single module-level object and a psycopg pool can't be
# reopened once closed, so it's opened once here and shared by every test file.
@pytest.fixture(scope="session", autouse=True)
async def database() -> AsyncIterator[None]:
    await db.pool.open()
    yield
    await clear_users()
    await db.pool.close()


# beforeEach: runs before every test.
@pytest.fixture(autouse=True)
async def clean_users() -> None:
    await clear_users()
