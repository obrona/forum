import db

from test_db_post import make_user_and_topic


async def make_post() -> tuple[int, int]:
    user_id, topic_id = await make_user_and_topic()
    post = (await db.create_post(topic_id, user_id, "a post"))["post"]
    return user_id, post["id"]


async def test_get_comments_empty() -> None:
    _, post_id = await make_post()

    result = await db.get_comments(post_id, None)
    assert result == {"page": 1, "total_pages": 1, "comments": []}


async def test_create_comment_top_level() -> None:
    user_id, post_id = await make_post()

    created = await db.create_comment(post_id, None, user_id, "hello")
    assert created["post_id"] == post_id
    assert created["parent_comment_id"] is None
    assert created["page"] == 1
    assert created["comment"]["content"] == "hello"
    assert created["comment"]["post_id"] == post_id
    assert created["comment"]["parent_comment_id"] is None
    assert created["comment"]["username"] == "alice"
    # comment matches what get_comments returns for it
    assert created["comment"] == (await db.get_comments(post_id, None))["comments"][0]


async def test_create_comment_page() -> None:
    user_id, post_id = await make_post()

    for i in range(11):
        created = await db.create_comment(post_id, None, user_id, f"c {i}")
    assert created["page"] == 2  # 11th comment lands on page 2


async def test_get_comments_paging() -> None:
    user_id, post_id = await make_post()
    for i in range(12):
        await db.create_comment(post_id, None, user_id, f"c {i}")

    first = await db.get_comments(post_id, None, 1)
    assert first["page"] == 1
    assert first["total_pages"] == 2
    assert [c["content"] for c in first["comments"]] == [f"c {i}" for i in range(10)]

    # no page -> last page; out of range is clipped
    for page in (None, 99):
        last = await db.get_comments(post_id, None, page)
        assert last["page"] == 2
        assert [c["content"] for c in last["comments"]] == ["c 10", "c 11"]
    assert (await db.get_comments(post_id, None, 0))["page"] == 1


async def test_replies_are_separate_from_top_level() -> None:
    user_id, post_id = await make_post()
    parent = (await db.create_comment(post_id, None, user_id, "parent"))["comment"]

    reply = await db.create_comment(post_id, parent["id"], user_id, "reply")
    assert reply["post_id"] == post_id
    assert reply["parent_comment_id"] == parent["id"]
    assert reply["page"] == 1
    assert reply["comment"]["parent_comment_id"] == parent["id"]

    # top level only has the parent, replies only have the reply
    top = await db.get_comments(post_id, None)
    assert [c["content"] for c in top["comments"]] == ["parent"]
    replies = await db.get_comments(post_id, parent["id"])
    assert [c["content"] for c in replies["comments"]] == ["reply"]


async def test_update_comment() -> None:
    user_id, post_id = await make_post()
    for i in range(11):
        await db.create_comment(post_id, None, user_id, f"c {i}")
    first = (await db.get_comments(post_id, None, 1))["comments"][0]
    eleventh = (await db.get_comments(post_id, None, 2))["comments"][0]

    updated = await db.update_comment(first["id"], user_id, "edited")
    assert updated["post_id"] == post_id
    assert updated["parent_comment_id"] is None
    assert updated["page"] == 1
    assert updated["comment"]["content"] == "edited"
    assert updated["comment"]["updated_at"] >= first["updated_at"]
    # comment matches what get_comments returns for it
    assert updated["comment"] == (await db.get_comments(post_id, None, 1))["comments"][0]

    assert (await db.update_comment(eleventh["id"], user_id, "edited too"))["page"] == 2


async def test_update_reply() -> None:
    user_id, post_id = await make_post()
    parent = (await db.create_comment(post_id, None, user_id, "parent"))["comment"]
    reply = (await db.create_comment(post_id, parent["id"], user_id, "reply"))["comment"]

    updated = await db.update_comment(reply["id"], user_id, "edited")
    assert updated["post_id"] == post_id
    assert updated["parent_comment_id"] == parent["id"]
    assert updated["page"] == 1
    assert updated["comment"]["content"] == "edited"


async def test_update_comment_not_allowed() -> None:
    user_id, post_id = await make_post()
    comment = (await db.create_comment(post_id, None, user_id, "mine"))["comment"]

    # someone else can't edit it, and a missing comment returns None
    assert await db.update_comment(comment["id"], user_id + 1, "hacked") is None
    assert await db.update_comment(comment["id"] + 1000, user_id, "nope") is None
    assert (await db.get_comments(post_id, None))["comments"][0]["content"] == "mine"
