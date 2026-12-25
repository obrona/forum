package api

import (
	"backend_go/db"
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
)

type GetPostsInput struct {
	Page    int   `query:"page"`
	TopicID int64 `path:"topic_id"`
	pageSet bool
}

// Huma decodes both an omitted page and an explicit page=0 as zero.
func (input *GetPostsInput) Resolve(ctx huma.Context) []error {
	url := ctx.URL()
	query := url.Query()
	input.pageSet = query.Has("page")
	if input.pageSet && query.Get("page") == "" {
		return []error{&huma.ErrorDetail{Location: "query.page", Message: "invalid integer", Value: ""}}
	}
	return nil
}

type GetPostsOutput struct {
	Body db.GetPostsResult
}

func GetPosts(ctx context.Context, input *GetPostsInput) (*GetPostsOutput, error) {
	var page *int
	if input.pageSet {
		page = &input.Page
	}

	res, err := db.GetPosts(ctx, input.TopicID, page)
	if err != nil {
		return nil, err
	}

	return &GetPostsOutput{Body: res}, nil
}

type GetPostInput struct {
	PostID int64 `path:"post_id"`
}

type GetPostOutput struct {
	Body db.Post
}

func GetPost(ctx context.Context, input *GetPostInput) (*GetPostOutput, error) {
	res, err := db.GetPost(ctx, input.PostID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, huma.Error404NotFound("Post not found")
	} else if err != nil {
		return nil, err
	}

	return &GetPostOutput{Body: res}, nil
}

type CreatePostInput struct {
	Body struct {
		TopicID int64  `json:"topic_id"`
		Content string `json:"content"`
	}
}

type CreatePostOutput struct {
	Body db.CreatePostResult
}

func CreatePost(ctx context.Context, input *CreatePostInput) (*CreatePostOutput, error) {
	userID := ctx.Value(UserIDKey{}).(int64)

	out, err := db.CreatePost(ctx, input.Body.TopicID, userID, input.Body.Content)
	if err != nil {
		return nil, err
	}

	return &CreatePostOutput{Body: out}, nil
}

type UpdatePostInput struct {
	Body struct {
		PostID  int64  `json:"post_id"`
		Content string `json:"content"`
	}
}

type UpdatePostOutput struct {
	Body db.UpdatePostResult
}

func UpdatePost(ctx context.Context, input *UpdatePostInput) (*UpdatePostOutput, error) {
	userID := ctx.Value(UserIDKey{}).(int64)

	out, err := db.UpdatePost(ctx, input.Body.PostID, userID, input.Body.Content)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, huma.Error404NotFound("Post not found")
	} else if err != nil {
		return nil, err
	}

	return &UpdatePostOutput{Body: out}, nil
}
