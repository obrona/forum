package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrUserAlreadyExists = errors.New("username or email already taken")

type CreateUserResult struct {
	ID       int64
	Username string
	Email    string
}

func CreateUser(ctx context.Context, username, email, passwordHash string) (CreateUserResult, error) {
	zero, err := initCheck[CreateUserResult]()
	if err != nil {
		return zero, err
	}

	rows, err := pool.Query(
		ctx,
		`INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3) RETURNING id, username, email`,
		username,
		email,
		passwordHash,
	)
	var user CreateUserResult
	if err == nil {
		user, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[CreateUserResult])
	}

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
	ID       int64
	Username string
	Email    string
}

func UpdateUser(ctx context.Context, id int64, username, email, password_hash *string) (UpdateUserResult, error) {
	zero, err := initCheck[UpdateUserResult]()
	if err != nil {
		return zero, err
	}

	rows, err := pool.Query(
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
	)
	var user UpdateUserResult
	if err == nil {
		user, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[UpdateUserResult])
	}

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
	ID        int64
	Username  string
	Email     string
	UpdatedAt time.Time
}

func FetchUserByID(ctx context.Context, id int64) (FetchUserByIDResult, error) {
	zero, err := initCheck[FetchUserByIDResult]()
	if err != nil {
		return zero, err
	}

	rows, err := pool.Query(
		ctx,
		`SELECT id, username, email, updated_at FROM users WHERE id = $1`,
		id,
	)
	if err != nil {
		return zero, err
	}

	return pgx.CollectOneRow(rows, pgx.RowToStructByName[FetchUserByIDResult])
}

type FetchUserForLoginResult struct {
	ID       int64
	Username string
	Email    string
}

func FetchUserForLogin(ctx context.Context, username, password_hash string) (FetchUserForLoginResult, error) {
	zero, err := initCheck[FetchUserForLoginResult]()
	if err != nil {
		return zero, err
	}

	rows, err := pool.Query(
		ctx,
		`SELECT id, username, email FROM users WHERE username = $1 AND password_hash = $2`,
		username, password_hash,
	)
	if err != nil {
		return zero, err
	}

	return pgx.CollectOneRow(rows, pgx.RowToStructByName[FetchUserForLoginResult])
}
