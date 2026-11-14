import db


async def make_topic(content: str = "general") -> int:
    async with db.pool.connection() as conn:
        cur = await conn.execute(
            "INSERT INTO topics (content) VALUES (%s) RETURNING id", (content,)
        )
        return (await cur.fetchone())["id"]


async def make_user_and_topic() -> tuple[int, int]:
    user = await db.create_user("alice", "alice@example.com", "hash1")
    return user["id"], await make_topic()


async def test_get_posts() -> None:
    user_id, topic_id = await make_user_and_topic()
    for i in range(12):
        await db.create_post(topic_id, user_id, f"post {i}")

    # 12 posts -> page 1 has 10, page 2 has the remaining 2
    first = await db.get_posts(1)
    assert first["page"] == 1
    assert first["total_pages"] == 2
    assert [p["content"] for p in first["posts"]] == [f"post {i}" for i in range(10)]

    # out of range is clipped to the last page
    last = await db.get_posts(99)
    assert last["page"] == 2
    assert [p["content"] for p in last["posts"]] == ["post 10", "post 11"]


async def test_create_post() -> None:
    user_id, topic_id = await make_user_and_topic()

    assert await db.create_post(topic_id, user_id, "hello") == 1

    for i in range(10):
        page = await db.create_post(topic_id, user_id, f"post {i}")
    assert page == 2  # 11th post lands on page 2


async def test_update_post() -> None:
    user_id, topic_id = await make_user_and_topic()
    await db.create_post(topic_id, user_id, "hello")
    post_id = (await db.get_posts(1))["posts"][0]["id"]

    updated = await db.update_post(post_id, user_id, "edited")
    assert updated["id"] == post_id
    assert updated["content"] == "edited"

    # someone else can't edit it
    assert await db.update_post(post_id, user_id + 1, "hacked") is None


async def test_get_post_page() -> None:
    user_id, topic_id = await make_user_and_topic()
    for i in range(11):
        await db.create_post(topic_id, user_id, f"post {i}")
    posts = (await db.get_posts(1))["posts"]

    assert await db.get_post_page(posts[0]["id"]) == 1
    assert await db.get_post_page(posts[-1]["id"] + 1) == 2  # 11th post
