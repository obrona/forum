import jwt
import datetime as dt
import os

from email_validator import validate_email, EmailNotValidError
from argon2 import PasswordHasher
from argon2.exceptions import VerifyMismatchError, InvalidHashError

JWT_SECRET_KEY = os.environ['JWT_SECRET_KEY']
ALGORITHM = 'HS256'

def create_token(user_id: int, minutes: int = 1440) -> str:
    now = dt.datetime.now(dt.timezone.utc)
    payload = {
        'sub': str(user_id),
        'iat': now,
        'exp': now + dt.timedelta(minutes=minutes)
    }
    return jwt.encode(payload, JWT_SECRET_KEY, algorithm=ALGORITHM)


# returns (user_id, iat). iat is a utc datetime.
# raises jwt.ExpiredSignatureError / jwt.InvalidTokenError if the token is bad.
def decode_token(token: str) -> tuple[int, dt.datetime]:
    payload = jwt.decode(
        token, JWT_SECRET_KEY, algorithms=[ALGORITHM],
        options={'require': ['sub', 'iat', 'exp']}
    )
    user_id = int(payload['sub'])
    iat = dt.datetime.fromtimestamp(payload['iat'], tz=dt.timezone.utc)
    return user_id, iat


# argon2id with the library's recommended defaults. salt is generated per hash
# and stored inside the hash string, so there's no separate salt column.
password_hasher = PasswordHasher(memory_cost=32, time_cost=1, parallelism=1)

def hash_password(password: str) -> str:
    return password_hasher.hash(password)


# compare a plain password against a stored hash.
def check_password(password: str, password_hash: str) -> bool:
    try:
        return password_hasher.verify(password_hash, password)
    except (VerifyMismatchError, InvalidHashError):
        return False


# only req is 4 characters
def verify_username(username: str) -> bool:
    return len(username) >= 4


# just be a syntactically correct email.
def verify_email(email: str) -> bool:
    try:
        validate_email(email, check_deliverability=False)
        return True
    except EmailNotValidError:
        return False


# only req is 4 characters
def verify_password(password: str) -> bool:
    return len(password) >= 4
