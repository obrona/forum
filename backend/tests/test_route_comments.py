import asyncio
from collections.abc import AsyncIterator

import pytest
from httpx import ASGITransport, AsyncClient

import db
from route import app


@pytest.fixture
async def client() -> AsyncIterator[AsyncClient]:
    async with AsyncClient(transport=ASGITransport(app=app), base_url="http://test") as c:
        yield c


async def signup(client: AsyncClient, username: str) -> dict:
    res = await client.post("/signup", json={
        "username": username,
        "email": f"{username}@example.com",
        "password": "secret",
    })
    assert res.status_code == 200
    return {"Authorization": f"Bearer {res.json()['token']}"}


# signs up alice, makes a topic and a post; returns (auth headers, post id)
async def setup(client: AsyncClient) -> tuple[dict, int]:
    headers = await signup(client, "alice")
    async with db.pool.connection() as conn:
        cur = await conn.execute("INSERT INTO topics (content) VALUES ('general') RETURNING id")
        topic_id = (await cur.fetchone())["id"]

    res = await client.post("/posts", headers=headers, json={"topic_id": topic_id, "content": "a post"})
    assert res.status_code == 200
    return headers, res.json()["post"]["id"]


async def create_comment(client: AsyncClient, headers: dict, post_id: int, content: str,
                         parent_comment_id: int | None = None):
    return await client.post("/comments", headers=headers, json={
        "post_id": post_id,
        "parent_comment_id": parent_comment_id,
        "content": content,
    })


async def test_create_and_get_top_comments(client: AsyncClient):
    headers, post_id = await setup(client)

    res = await create_comment(client, headers, post_id, "hello")
    assert res.status_code == 200
    created = res.json()
    assert created["post_id"] == post_id
    assert created["parent_comment_id"] is None
    assert created["page"] == 1
    assert created["comment"]["content"] == "hello"
    assert created["comment"]["username"] == "alice"

    # no page param -> last page
    res = await client.get(f"/comments/{post_id}", headers=headers)
    assert res.status_code == 200
    body = res.json()
    assert body["page"] == 1
    assert body["total_pages"] == 1
    assert [(c["content"], c["username"]) for c in body["comments"]] == [("hello", "alice")]

    res = await client.get(f"/comments/{post_id}", headers=headers, params={"page": 1})
    assert res.status_code == 200
    assert res.json()["comments"][0]["content"] == "hello"


async def test_create_and_get_replies(client: AsyncClient):
    headers, post_id = await setup(client)
    parent_id = (await create_comment(client, headers, post_id, "parent")).json()["comment"]["id"]

    res = await create_comment(client, headers, post_id, "reply", parent_id)
    assert res.status_code == 200
    created = res.json()
    assert created["parent_comment_id"] == parent_id
    assert created["comment"]["parent_comment_id"] == parent_id

    res = await client.get(f"/comments/{post_id}/{parent_id}", headers=headers)
    assert res.status_code == 200
    assert [c["content"] for c in res.json()["comments"]] == ["reply"]

    # the reply doesn't show up in the top-level list
    res = await client.get(f"/comments/{post_id}", headers=headers)
    assert [c["content"] for c in res.json()["comments"]] == ["parent"]


async def test_create_comment_without_parent_field(client: AsyncClient):
    # leaving parent_comment_id out should mean a top-level comment
    headers, post_id = await setup(client)
    res = await client.post("/comments", headers=headers, json={"post_id": post_id, "content": "hello"})
    assert res.status_code == 200
    assert res.json()["parent_comment_id"] is None


async def test_create_comment_bad_post_or_parent(client: AsyncClient):
    headers, post_id = await setup(client)

    # post that doesn't exist
    res = await create_comment(client, headers, post_id + 1000, "hello")
    assert res.status_code in (400, 404)

    # parent that doesn't exist
    res = await create_comment(client, headers, post_id, "hello", 1000)
    assert res.status_code in (400, 404)


async def test_comment_paging(client: AsyncClient):
    headers, post_id = await setup(client)
    for i in range(11):
        res = await create_comment(client, headers, post_id, f"c {i}")
    assert res.json()["page"] == 2  # 11th comment lands on page 2

    res = await client.get(f"/comments/{post_id}", headers=headers, params={"page": 1})
    body = res.json()
    assert body["total_pages"] == 2
    assert len(body["comments"]) == 10

    res = await client.get(f"/comments/{post_id}", headers=headers)
    assert res.json()["page"] == 2
    assert [c["content"] for c in res.json()["comments"]] == ["c 10"]


async def test_update_comment(client: AsyncClient):
    headers, post_id = await setup(client)
    comment_id = (await create_comment(client, headers, post_id, "hello")).json()["comment"]["id"]

    res = await client.patch("/comments", headers=headers, json={"comment_id": comment_id, "content": "edited"})
    assert res.status_code == 200
    body = res.json()
    assert body["post_id"] == post_id
    assert body["parent_comment_id"] is None
    assert body["page"] == 1
    assert body["comment"]["id"] == comment_id
    assert body["comment"]["content"] == "edited"

    comments = (await db.get_comments(post_id, None))["comments"]
    assert comments[0]["content"] == "edited"


async def test_update_comment_not_found(client: AsyncClient):
    headers, post_id = await setup(client)
    comment_id = (await create_comment(client, headers, post_id, "hello")).json()["comment"]["id"]

    # comment that doesn't exist
    res = await client.patch("/comments", headers=headers, json={"comment_id": comment_id + 1, "content": "x"})
    assert res.status_code == 404

    # someone else's comment
    bob_headers = await signup(client, "bobby")
    res = await client.patch("/comments", headers=bob_headers, json={"comment_id": comment_id, "content": "hacked"})
    assert res.status_code == 404

    comments = (await db.get_comments(post_id, None))["comments"]
    assert comments[0]["content"] == "hello"


@pytest.mark.parametrize("method,path,body", [
    ("GET", "/comments/1", None),
    ("GET", "/comments/1/1", None),
    ("GET", "/comments/1/stream?page=1", None),
    ("POST", "/comments", {"post_id": 1, "parent_comment_id": None, "content": "x"}),
    ("PATCH", "/comments", {"comment_id": 1, "content": "x"}),
])
async def test_comment_routes_require_auth(client: AsyncClient, method: str, path: str, body: dict | None):
    res = await client.request(method, path, json=body)
    assert res.status_code in (401, 403)


async def test_create_reply_sends_sse_update(client: AsyncClient):
    from route import stream_comment_updates

    headers, post_id = await setup(client)
    parent_id = (await create_comment(client, headers, post_id, "parent")).json()["comment"]["id"]

    # httpx's ASGI transport can't stream, so drive the SSE generator directly
    stream = stream_comment_updates(post_id=post_id, page=1, parent_comment_id=parent_id, user_id=1)
    next_event = asyncio.create_task(anext(stream))
    await asyncio.sleep(0)  # let the generator subscribe

    res = await create_comment(client, headers, post_id, "reply", parent_id)
    assert res.status_code == 200

    event = await asyncio.wait_for(next_event, timeout=5)
    assert event.event == "update"
    assert event.data.id == res.json()["comment"]["id"]
    assert event.data.content == "reply"
    assert event.data.username == "alice"

    await stream.aclose()


async def test_update_comment_sends_sse_update(client: AsyncClient):
    from route import stream_comment_updates

    headers, post_id = await setup(client)
    parent_id = (await create_comment(client, headers, post_id, "parent")).json()["comment"]["id"]
    reply_id = (await create_comment(client, headers, post_id, "reply", parent_id)).json()["comment"]["id"]

    stream = stream_comment_updates(post_id=post_id, page=1, parent_comment_id=parent_id, user_id=1)
    next_event = asyncio.create_task(anext(stream))
    await asyncio.sleep(0)

    res = await client.patch("/comments", headers=headers, json={"comment_id": reply_id, "content": "edited"})
    assert res.status_code == 200

    event = await asyncio.wait_for(next_event, timeout=5)
    assert event.event == "update"
    assert event.data.id == reply_id
    assert event.data.content == "edited"

    await stream.aclose()


async def test_create_top_comment_sends_sse_update(client: AsyncClient):
    from route import stream_comment_updates

    headers, post_id = await setup(client)

    # parent_comment_id defaults to None -> top-level stream
    stream = stream_comment_updates(post_id=post_id, page=1, user_id=1)
    next_event = asyncio.create_task(anext(stream))
    await asyncio.sleep(0)

    res = await create_comment(client, headers, post_id, "hello")
    assert res.status_code == 200

    event = await asyncio.wait_for(next_event, timeout=5)
    assert event.event == "update"
    assert event.data.id == res.json()["comment"]["id"]

    await stream.aclose()


def test_stream_route_not_shadowed_by_replies():
    paths = [(r.path, r.endpoint.__name__) for r in app.routes if getattr(r, "path", "").startswith("/comments/")]
    assert paths.index(("/comments/{post_id}/stream", "stream_comment_updates")) < \
        paths.index(("/comments/{post_id}/{parent_comment_id}", "get_replies"))
