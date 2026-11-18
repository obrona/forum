from collections.abc import AsyncIterator

import pytest
from httpx import ASGITransport, AsyncClient

import db
from route import app


@pytest.fixture
async def client() -> AsyncIterator[AsyncClient]:
    async with AsyncClient(transport=ASGITransport(app=app), base_url="http://test") as c:
        yield c


async def signup(client: AsyncClient) -> str:
    res = await client.post("/signup", json={
        "username": "alice",
        "email": "alice@example.com",
        "password": "secret",
    })
    assert res.status_code == 200
    return res.json()["token"]


async def test_get_topics(client: AsyncClient):
    token = await signup(client)
    async with db.pool.connection() as conn:
        cur = await conn.execute(
            "INSERT INTO topics (content) VALUES ('general'), ('random') RETURNING id, content"
        )
        expected = sorted(await cur.fetchall(), key=lambda topic: topic["id"])

    assert sorted(await db.get_all_topics(), key=lambda topic: topic["id"]) == expected

    res = await client.get("/topics", headers={"Authorization": f"Bearer {token}"})
    assert res.status_code == 200
    assert sorted(res.json(), key=lambda topic: topic["id"]) == expected


async def test_get_topics_requires_auth(client: AsyncClient):
    res = await client.get("/topics")
    assert res.status_code in (401, 403)
