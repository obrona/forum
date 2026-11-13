from datetime import datetime

import pytest

import db


async def fetch_user(user_id: int) -> dict | None:
    async with db.pool.connection() as conn:
        cur = await conn.execute(
            "SELECT username, email, password_hash FROM users WHERE id = %s", (user_id,)
        )
        return await cur.fetchone()


async def test_create_user() -> None:
    user = await db.create_user("alice", "alice@example.com", "hash1")
    user_id = user["id"]

    assert user == {
        "id": user_id,
        "username": "alice",
        "email": "alice@example.com",
    }

    assert await fetch_user(user_id) == {
        "username": "alice",
        "email": "alice@example.com",
        "password_hash": "hash1",
    }

    with pytest.raises(db.UserAlreadyExists):
        await db.create_user("alice", "other@example.com", "hash2")


async def test_update_user() -> None:
    user = await db.create_user("alice", "alice@example.com", "hash1")
    user_id = user["id"]

    updated_user = await db.update_user(user_id, None, "new@example.com", None)
    assert updated_user == {
        "id": user_id,
        "username": "alice",
        "email": "new@example.com",
    }
    assert await fetch_user(user_id) == {
        "username": "alice",
        "email": "new@example.com",
        "password_hash": "hash1",
    }

    assert await db.update_user(999_999, "ghost", None, None) is None


async def test_fetch_user() -> None:
    user = await db.create_user("alice", "alice@example.com", "hash1")

    fetched_user = await db.fetch_user(user["id"])
    assert isinstance(fetched_user["updated_at"], datetime)
    assert fetched_user["updated_at"].utcoffset() is not None
    assert fetched_user == {**user, "updated_at": fetched_user["updated_at"]}
    assert await db.fetch_user(999_999) is None


async def test_fetch_user_for_login() -> None:
    user = await db.create_user("alice", "alice@example.com", "hash1")

    assert await db.fetch_user_for_login("alice", "hash1") == user
    assert await db.fetch_user_for_login("alice", "wrong") is None
    assert await db.fetch_user_for_login("nobody", "hash1") is None
