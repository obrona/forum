package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrUserAlreadyExists = errors.New("username or email already taken")

type CreateUserResult struct {
	id       int64
	Username string
	Email    string
}

func CreateUser(ctx context.Context, username, email, passwordHash string) (CreateUserResult, error) {
	zero, e := initCheck[CreateUserResult]()
	if e != nil {
		return zero, e
	}

	var user CreateUserResult
	err := pool.QueryRow(
		ctx,
		`INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3) RETURNING id, username, email`,
		username,
		email,
		passwordHash,
	).Scan(&user.id, &user.Username, &user.Email)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return CreateUserResult{}, ErrUserAlreadyExists
		}
		return CreateUserResult{}, err
	}

	return user, nil
}

type UpdateUserResult struct {
	id       int64
	username string
	email    string
}

func UpdateUser(ctx context.Context, id int64, username, email, password_hash *string) (UpdateUserResult, error) {
	zero, e := initCheck[UpdateUserResult]()
	if e != nil {
		return zero, e
	}

	var user UpdateUserResult
	err := pool.QueryRow(
		ctx,
		`
		UPDATE users SET
			username      = COALESCE($2, username),
			email         = COALESCE($3, email),
			password_hash = COALESCE($4, password_hash),
			updated_at    = now()
		WHERE id = $1
		RETURNING id, username, email
		`,
		id, username, email, password_hash,
	).Scan(&user.id, &user.username, &user.email)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return UpdateUserResult{}, ErrUserAlreadyExists
		}
		return UpdateUserResult{}, err
	}

	return user, nil
}

type FetchUserByIDResult struct {
	id        int64
	username  string
	email     string
	updatedAt time.Time
}

func FetchUserByID(ctx context.Context, id int64) (FetchUserByIDResult, error) {
	z, e := initCheck[FetchUserByIDResult]()
	if e != nil {
		return z, e
	}

	var user FetchUserByIDResult
	err := pool.QueryRow(
		ctx,
		`SELECT id, username, email, updated_at FROM users WHERE id = $1`,
		id,
	).Scan(&user.id, &user.username, &user.email, &user.updatedAt)

	return user, err
}

type FetchUserForLoginResult struct {
	id       int64
	username string
	email    string
}

func FetchUserForLogin(ctx context.Context, username, password_hash string) (FetchUserForLoginResult, error) {
	z, e := initCheck[FetchUserForLoginResult]()
	if e != nil {
		return z, e
	}

	var user FetchUserForLoginResult
	err := pool.QueryRow(
		ctx,
		`SELECT id, username, email FROM users WHERE username = $1 AND password_hash = $2`,
		username, password_hash,
	).Scan(&user.id, &user.username, &user.email)

	return user, err
}
