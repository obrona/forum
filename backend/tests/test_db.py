import os
import pytest

# Wipes tables, so make sure this is never pointed at a real database.
assert os.environ.get("DATABASE_URL", "").endswith("_test"), (
    "run with: uv run --env-file .env.test pytest"
)

import db

async def clear_users():
    async with db.pool.connection() as conn:
        await conn.execute("TRUNCATE users RESTART IDENTITY")


async def fetch_user(user_id: int) -> dict | None:
    """Read a user straight from the table, bypassing the code under test."""
    async with db.pool.connection() as conn:
        cur = await conn.execute(
            "SELECT username, email, password_hash FROM users WHERE id = %s", (user_id,)
        )
        return await cur.fetchone()


# beforeAll / afterAll: runs once for this file.
@pytest.fixture(scope="module", autouse=True)
async def database():
    await db.pool.open()
    yield
    await clear_users()  # afterAll
    await db.pool.close()


# beforeEach: runs before every test in this file.
@pytest.fixture(autouse=True)
async def clean_users(database):
    await clear_users()


async def test_create_user():
    user_id = await db.create_user("alice", "alice@example.com", "hash1")

    assert await fetch_user(user_id) == {
        "username": "alice",
        "email": "alice@example.com",
        "password_hash": "hash1",
    }

    with pytest.raises(db.UserAlreadyExists):
        await db.create_user("alice", "other@example.com", "hash2")


async def test_update_user():
    user_id = await db.create_user("alice", "alice@example.com", "hash1")

    assert await db.update_user(user_id, None, "new@example.com", None) == user_id
    assert await fetch_user(user_id) == {
        "username": "alice",
        "email": "new@example.com",
        "password_hash": "hash1",
    }

    assert await db.update_user(999_999, "ghost", None, None) is None
