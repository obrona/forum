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
    bob = await db.create_user("bob", "bob@example.com", "hash2")
    other_topic = await make_topic("other")
    for i in range(12):
        # alternate authors so we can check each post is joined to its own user
        author = user_id if i % 2 == 0 else bob["id"]
        await db.create_post(topic_id, author, f"post {i}")
        # noise in another topic must not show up or affect paging
        await db.create_post(other_topic, user_id, f"other {i}")

    # 12 posts -> page 1 has 10, page 2 has the remaining 2
    first = await db.get_posts(topic_id, 1)
    assert first["page"] == 1
    assert first["total_pages"] == 2
    assert [p["content"] for p in first["posts"]] == [f"post {i}" for i in range(10)]
    assert [p["username"] for p in first["posts"]] == ["alice", "bob"] * 5
    assert [p["user_id"] for p in first["posts"]] == [user_id, bob["id"]] * 5

    # out of range is clipped to the last page
    last = await db.get_posts(topic_id, 99)
    assert last["page"] == 2
    assert [p["content"] for p in last["posts"]] == ["post 10", "post 11"]
    assert [p["username"] for p in last["posts"]] == ["alice", "bob"]

    # below range is clipped to the first page
    assert (await db.get_posts(topic_id, 0))["page"] == 1

    # no page -> last page
    default = await db.get_posts(topic_id)
    assert default["page"] == 2
    assert [p["content"] for p in default["posts"]] == ["post 10", "post 11"]


async def test_get_posts_empty_topic() -> None:
    topic_id = await make_topic()

    result = await db.get_posts(topic_id)
    assert result == {"page": 1, "total_pages": 1, "posts": []}


async def test_create_post() -> None:
    user_id, topic_id = await make_user_and_topic()
    other_topic = await make_topic("other")

    created = await db.create_post(topic_id, user_id, "hello")
    assert created["topic_id"] == topic_id
    assert created["page"] == 1
    # post matches what get_posts returns for it
    assert created["post"] == (await db.get_posts(topic_id, 1))["posts"][0]
    assert created["post"]["username"] == "alice"

    for i in range(10):
        created = await db.create_post(topic_id, user_id, f"post {i}")
    assert created["page"] == 2  # 11th post lands on page 2
    assert created["post"]["content"] == "post 9"

    # page is counted per topic, so the other topic starts on page 1
    created = await db.create_post(other_topic, user_id, "first")
    assert created["topic_id"] == other_topic
    assert created["page"] == 1


async def test_update_post() -> None:
    user_id, topic_id = await make_user_and_topic()
    for i in range(11):
        await db.create_post(topic_id, user_id, f"post {i}")
    first_id = (await db.get_posts(topic_id, 1))["posts"][0]["id"]
    eleventh_id = (await db.get_posts(topic_id, 2))["posts"][0]["id"]

    updated = await db.update_post(first_id, user_id, "edited")
    assert updated["topic_id"] == topic_id
    assert updated["page"] == 1
    assert updated["post"]["id"] == first_id
    assert updated["post"]["content"] == "edited"
    # post matches what get_posts returns for it
    assert updated["post"] == (await db.get_posts(topic_id, 1))["posts"][0]

    assert (await db.update_post(eleventh_id, user_id, "edited too"))["page"] == 2

    post_id = first_id

    # someone else can't edit it
    assert await db.update_post(post_id, user_id + 1, "hacked") is None


async def test_get_post_page() -> None:
    user_id, topic_id = await make_user_and_topic()
    other_topic = await make_topic("other")
    for i in range(11):
        await db.create_post(topic_id, user_id, f"post {i}")
        # interleaved posts in another topic must not shift the page
        await db.create_post(other_topic, user_id, f"other {i}")

    first_page = (await db.get_posts(topic_id, 1))["posts"]
    eleventh = (await db.get_posts(topic_id, 2))["posts"][0]

    assert await db.get_post_page(topic_id, first_page[0]["id"]) == 1
    assert await db.get_post_page(topic_id, first_page[-1]["id"]) == 1
    assert await db.get_post_page(topic_id, eleventh["id"]) == 2


async def test_get_post() -> None:
    user_id, topic_id = await make_user_and_topic()
    created = (await db.create_post(topic_id, user_id, "hello"))["post"]

    post = await db.get_post(created["id"])
    assert post == created

    assert await db.get_post(created["id"] + 1000) is None


async def test_cursor_get_posts() -> None:
    user_id, topic_id = await make_user_and_topic()
    bob = await db.create_user("bob", "bob@example.com", "hash2")
    page_size = db.CURSOR_POST_PER_PAGE
    for i in range(page_size + 5):
        await db.create_post(topic_id, user_id, f"post {i}")
        # another user's posts must not show up
        await db.create_post(topic_id, bob["id"], f"bob {i}")

    # default is newest first
    first = await db.cursor_get_posts(user_id)
    assert [p["content"] for p in first["posts"]] == [f"post {i}" for i in range(page_size + 4, 4, -1)]
    assert all(p["username"] == "alice" and p["topic_content"] == "general" for p in first["posts"])
    assert first["next_cursor"] == first["posts"][-1]["id"]

    # following the cursor gives the rest, then no more pages
    second = await db.cursor_get_posts(user_id, "desc", first["next_cursor"])
    assert [p["content"] for p in second["posts"]] == [f"post {i}" for i in range(4, -1, -1)]
    assert second["next_cursor"] is None

    # asc starts from the oldest
    asc = await db.cursor_get_posts(user_id, "asc")
    assert asc["posts"][0]["content"] == "post 0"


async def test_cursor_get_posts() -> None:
    user_id, topic_id = await make_user_and_topic()
    bob = await db.create_user("bob", "bob@example.com", "hash2")
    page_size = db.CURSOR_POST_PER_PAGE
    for i in range(page_size + 5):
        await db.create_post(topic_id, user_id, f"post {i}")
        # another user's posts must not show up
        await db.create_post(topic_id, bob["id"], f"bob {i}")

    # default is newest first
    first = await db.cursor_get_posts(user_id)
    assert [p["content"] for p in first["posts"]] == [f"post {i}" for i in range(page_size + 4, 4, -1)]
    assert all(p["username"] == "alice" and p["topic_content"] == "general" for p in first["posts"])
    assert first["next_cursor"] == first["posts"][-1]["id"]

    # following the cursor gives the rest, then no more pages
    second = await db.cursor_get_posts(user_id, "desc", first["next_cursor"])
    assert [p["content"] for p in second["posts"]] == [f"post {i}" for i in range(4, -1, -1)]
    assert second["next_cursor"] is None

    # asc starts from the oldest
    asc = await db.cursor_get_posts(user_id, "asc")
    assert asc["posts"][0]["content"] == "post 0"
