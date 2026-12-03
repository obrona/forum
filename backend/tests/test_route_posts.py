from collections.abc import AsyncIterator

import pytest
from httpx import ASGITransport, AsyncClient

import db
from route import app


@pytest.fixture
async def client() -> AsyncIterator[AsyncClient]:
    async with AsyncClient(transport=ASGITransport(app=app), base_url="http://test") as c:
        yield c


# signs up alice and makes a topic; returns (auth headers, topic id)
async def setup(client: AsyncClient) -> tuple[dict, int]:
    res = await client.post("/signup", json={
        "username": "alice",
        "email": "alice@example.com",
        "password": "secret",
    })
    assert res.status_code == 200
    headers = {"Authorization": f"Bearer {res.json()['token']}"}

    async with db.pool.connection() as conn:
        cur = await conn.execute("INSERT INTO topics (content) VALUES ('general') RETURNING id")
        topic_id = (await cur.fetchone())["id"]
    return headers, topic_id


async def test_create_and_get_posts(client: AsyncClient):
    headers, topic_id = await setup(client)

    res = await client.post("/posts", headers=headers, json={"topic_id": topic_id, "content": "hello"})
    assert res.status_code == 200
    created = res.json()
    assert created["topic_id"] == topic_id
    assert created["page"] == 1  # lands on page 1
    assert created["post"]["content"] == "hello"
    assert created["post"]["username"] == "alice"

    # no page param -> last page
    res = await client.get(f"/posts/{topic_id}", headers=headers)
    assert res.status_code == 200
    body = res.json()
    assert body["page"] == 1
    assert body["total_pages"] == 1
    assert [(p["content"], p["username"]) for p in body["posts"]] == [("hello", "alice")]

    res = await client.get(f"/posts/{topic_id}", headers=headers, params={"page": 1})
    assert res.status_code == 200
    assert res.json()["posts"][0]["content"] == "hello"


async def test_update_post(client: AsyncClient):
    headers, topic_id = await setup(client)
    await client.post("/posts", headers=headers, json={"topic_id": topic_id, "content": "hello"})
    post_id = (await client.get(f"/posts/{topic_id}", headers=headers)).json()["posts"][0]["id"]

    res = await client.patch("/posts", headers=headers, json={"post_id": post_id, "content": "edited"})
    assert res.status_code == 200
    body = res.json()
    assert body["topic_id"] == topic_id
    assert body["page"] == 1
    assert body["post"]["id"] == post_id
    assert body["post"]["content"] == "edited"
    assert body["post"]["username"] == "alice"
    assert "updated_at" in body["post"]

    posts = (await db.get_posts(topic_id))["posts"]
    assert posts[0]["content"] == "edited"


async def test_update_post_not_found(client: AsyncClient):
    headers, topic_id = await setup(client)
    await client.post("/posts", headers=headers, json={"topic_id": topic_id, "content": "hello"})
    post_id = (await client.get(f"/posts/{topic_id}", headers=headers)).json()["posts"][0]["id"]

    # post that doesn't exist
    res = await client.patch("/posts", headers=headers, json={"post_id": post_id + 1, "content": "edited"})
    assert res.status_code == 404

    # someone else's post
    res = await client.post("/signup", json={
        "username": "bobby",
        "email": "bob@example.com",
        "password": "secret",
    })
    assert res.status_code == 200
    bob_headers = {"Authorization": f"Bearer {res.json()['token']}"}
    res = await client.patch("/posts", headers=bob_headers, json={"post_id": post_id, "content": "hacked"})
    assert res.status_code == 404

    posts = (await db.get_posts(topic_id))["posts"]
    assert posts[0]["content"] == "hello"


async def test_create_post_requires_auth(client: AsyncClient):
    _, topic_id = await setup(client)
    res = await client.post("/posts", json={"topic_id": topic_id, "content": "hello"})
    assert res.status_code in (401, 403)


async def test_get_posts_requires_auth(client: AsyncClient):
    _, topic_id = await setup(client)
    res = await client.get(f"/posts/{topic_id}")
    assert res.status_code in (401, 403)


async def test_create_post_sends_sse_update(client: AsyncClient):
    from route import stream_post_updates
    import asyncio

    headers, topic_id = await setup(client)

    # subscribe to page 1 of the topic (httpx's ASGI transport can't stream, so drive the SSE generator directly)
    stream = stream_post_updates(topic_id=topic_id, page=1, user_id=1)
    next_event = asyncio.create_task(anext(stream))
    await asyncio.sleep(0)  # let the generator subscribe

    res = await client.post("/posts", headers=headers, json={"topic_id": topic_id, "content": "hello"})
    assert res.status_code == 200

    event = await asyncio.wait_for(next_event, timeout=5)
    assert event.event == "update"
    assert event.data.id == res.json()["post"]["id"]
    assert event.data.content == "hello"
    assert event.data.username == "alice"

    await stream.aclose()


async def test_get_post(client: AsyncClient):
    headers, topic_id = await setup(client)
    created = (await client.post("/posts", headers=headers, json={"topic_id": topic_id, "content": "hello"})).json()["post"]

    res = await client.get(f"/post/{created['id']}", headers=headers)
    assert res.status_code == 200
    assert res.json() == created
    assert set(res.json()) == {"id", "content", "user_id", "updated_at", "username"}

    res = await client.get(f"/post/{created['id'] + 1000}", headers=headers)
    assert res.status_code == 404


async def test_get_post_requires_auth(client: AsyncClient):
    res = await client.get("/post/1")
    assert res.status_code in (401, 403)


async def test_cursor_get_posts(client: AsyncClient):
    headers, topic_id = await setup(client)
    page_size = db.CURSOR_POST_PER_PAGE
    for i in range(page_size + 1):
        res = await client.post("/posts", headers=headers, json={"topic_id": topic_id, "content": f"post {i}"})
        assert res.status_code == 200

    res = await client.get("/my-posts/cursor", headers=headers, params={"order": "asc"})
    assert res.status_code == 200
    first = res.json()
    assert [p["content"] for p in first["posts"]] == [f"post {i}" for i in range(page_size)]
    assert first["next_cursor"] == first["posts"][-1]["id"]

    res = await client.get("/my-posts/cursor", headers=headers, params={"order": "asc", "cursor": first["next_cursor"]})
    assert res.status_code == 200
    assert [p["content"] for p in res.json()["posts"]] == [f"post {page_size}"]
    assert res.json()["next_cursor"] is None


async def test_cursor_get_posts(client: AsyncClient):
    headers, topic_id = await setup(client)
    page_size = db.CURSOR_POST_PER_PAGE
    for i in range(page_size + 1):
        res = await client.post("/posts", headers=headers, json={"topic_id": topic_id, "content": f"post {i}"})
        assert res.status_code == 200

    res = await client.get("/my-posts/cursor", headers=headers, params={"order": "asc"})
    assert res.status_code == 200
    first = res.json()
    assert [p["content"] for p in first["posts"]] == [f"post {i}" for i in range(page_size)]
    assert first["next_cursor"] == first["posts"][-1]["id"]

    res = await client.get("/my-posts/cursor", headers=headers, params={"order": "asc", "cursor": first["next_cursor"]})
    assert res.status_code == 200
    assert [p["content"] for p in res.json()["posts"]] == [f"post {page_size}"]
    assert res.json()["next_cursor"] is None
