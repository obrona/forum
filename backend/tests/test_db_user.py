import pytest

import db


async def fetch_user(user_id: int) -> dict | None:
    async with db.pool.connection() as conn:
        cur = await conn.execute(
            "SELECT username, email, password_hash FROM users WHERE id = %s", (user_id,)
        )
        return await cur.fetchone()


async def test_create_user() -> None:
    user_id = await db.create_user("alice", "alice@example.com", "hash1")

    assert await fetch_user(user_id) == {
        "username": "alice",
        "email": "alice@example.com",
        "password_hash": "hash1",
    }

    with pytest.raises(db.UserAlreadyExists):
        await db.create_user("alice", "other@example.com", "hash2")


async def test_update_user() -> None:
    user_id = await db.create_user("alice", "alice@example.com", "hash1")

    assert await db.update_user(user_id, None, "new@example.com", None) == user_id
    assert await fetch_user(user_id) == {
        "username": "alice",
        "email": "new@example.com",
        "password_hash": "hash1",
    }

    assert await db.update_user(999_999, "ghost", None, None) is None
