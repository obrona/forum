package db

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type Topic struct {
	ID      int64  `json:"id"`
	Content string `json:"content"`
}

func GetAllTopics(ctx context.Context) ([]Topic, error) {
	zero, err := initCheck[[]Topic]()
	if err != nil {
		return zero, err
	}

	rows, err := pool.Query(
		ctx,
		`SELECT id, content FROM topics`,
	)
	if err != nil {
		return zero, err
	}

	topics, err := pgx.CollectRows(rows, pgx.RowToStructByName[Topic])
	if err != nil {
		return zero, err
	}

	return topics, nil
}
