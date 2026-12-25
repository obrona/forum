package api

import (
	"backend_go/db"
	"context"
)

type GetAllTopicsOutput struct {
	Body []db.Topic
}

func GetAllTopics(ctx context.Context, _ *struct{}) (*GetAllTopicsOutput, error) {
	topics, err := db.GetAllTopics(ctx)
	if err != nil {
		return nil, databaseError(err)
	}

	return &GetAllTopicsOutput{Body: topics}, nil
}
