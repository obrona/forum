from collections.abc import AsyncIterator

import pytest
from httpx import ASGITransport, AsyncClient

import db
import utils
from route import app


# ASGITransport doesn't run the app's lifespan; the pool is opened in conftest.py.
@pytest.fixture
async def client() -> AsyncIterator[AsyncClient]:
    async with AsyncClient(transport=ASGITransport(app=app), base_url="http://test") as c:
        yield c


async def test_signup(client: AsyncClient):
    res = await client.post("/signup", json={
        "username": "alice",
        "email": "alice@example.com",
        "password": "secret",
    })
    assert res.status_code == 200
    
    body = res.json()
    user_id, _ = utils.decode_token(body["token"])
    assert body["user_id"] == user_id

    user = await db.fetch_user(user_id)
    assert user["username"] == "alice"
    assert user["email"] == "alice@example.com"


async def test_update_login(client: AsyncClient):
    res = await client.post("/signup", json={
            "username": "alice",
            "email": "alice@example.com",
            "password": "secret",
    })
    assert res.status_code == 200

    body = res.json()
    user_id = body['user_id']
    token = body['token']

    res = await client.patch(
        "/update-login-info",
        headers={"Authorization": f"Bearer {token}"},
        json={
            "username": "alice2",
            "email": "alice2@example.com",
            "password": "newsecret",
        },
    )
    assert res.status_code == 200

    body = res.json()
    assert body["user_id"] == user_id
    new_user_id, _ = utils.decode_token(body["token"])
    assert new_user_id == user_id

    user = await db.fetch_user(user_id)
    assert user["username"] == "alice2"
    assert user["email"] == "alice2@example.com"
    assert utils.check_password("newsecret", user["password_hash"])



async def test_update_login_partial(client: AsyncClient):
    res = await client.post("/signup", json={
        "username": "alice",
        "email": "alice@example.com",
        "password": "secret",
    })
    assert res.status_code == 200
    body = res.json()
    user_id = body["user_id"]
    token = body["token"]

    # only send email; username and password should stay the same
    res = await client.patch(
        "/update-login-info",
        headers={"Authorization": f"Bearer {token}"},
        json={"email": "alice2@example.com"},
    )
    assert res.status_code == 200
    assert res.json()["user_id"] == user_id

    user = await db.fetch_user(user_id)
    assert user["username"] == "alice"
    assert user["email"] == "alice2@example.com"
    assert utils.check_password('secret', user['password_hash'])


async def test_login_bad_credentials(client: AsyncClient):
    res = await client.post("/signup", json={
        "username": "alice",
        "email": "alice@example.com",
        "password": "secret",
    })
    assert res.status_code == 200

    # wrong password and unknown user get the same response
    for creds in ({"username": "alice", "password": "wrong"},
                  {"username": "nobody", "password": "secret"}):
        res = await client.post("/login", json=creds)
        assert res.status_code == 401
        assert res.json()["detail"] == "Invalid username or password"
