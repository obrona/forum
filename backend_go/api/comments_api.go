package api

import (
	"backend_go/db"
	"backend_go/pubsub"
	"context"
	"errors"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/sse"
	"github.com/jackc/pgx/v5"
)

// Huma doesn't support pointer query params, so -1 means "not provided".
// Client-supplied values for page and parent_comment_id must be >= 1.
type GetCommentsInput struct {
	PostID          int64 `path:"post_id"`
	ParentCommentID int64 `query:"parent_comment_id" default:"-1" minimum:"1"`
	Page            int64 `query:"page" default:"-1" minimum:"1"`
}

type GetCommentsOutput struct {
	Body db.GetCommentsResult
}

func GetComments(ctx context.Context, input *GetCommentsInput) (*GetCommentsOutput, error) {
	var page *int = nil
	if input.Page != -1 {
		page = new(int(input.Page))
	}

	var parentCommentID *int64 = nil
	if input.ParentCommentID != -1 {
		parentCommentID = new(int64(input.ParentCommentID))
	}

	res, err := db.GetComments(ctx, input.PostID, parentCommentID, page)
	if err != nil {
		return nil, err
	}

	return &GetCommentsOutput{Body: res}, nil
}

type CreateCommentInput struct {
	Body struct {
		PostID          int64  `json:"post_id"`
		ParentCommentID *int64 `json:"parent_comment_id" nullable:"true"`
		Content         string
	}
}

type CreateCommentOutput struct {
	Body db.CreateCommentResult
}

func CreateComment(ctx context.Context, input *CreateCommentInput) (*CreateCommentOutput, error) {
	userID := currentUser(ctx).ID
	res, err := db.CreateComment(ctx, input.Body.PostID, input.Body.ParentCommentID, userID, input.Body.Content)
	if err != nil {
		return nil, err
	}

	pubsub.CommentsPubSub.Publish(
		pubsub.CommentsPubSubKey(res.PostID, res.Page, res.ParentCommentID),
		res.Comment,
	)

	return &CreateCommentOutput{Body: res}, nil
}

type UpdateCommentInput struct {
	Body struct {
		CommentID int64  `json:"comment_id"`
		Content   string `json:"content"`
	}
}

type UpdateCommentOutput struct {
	Body db.UpdateCommentResult
}

func UpdateComment(ctx context.Context, input *UpdateCommentInput) (*UpdateCommentOutput, error) {
	userID := currentUser(ctx).ID
	res, err := db.UpdateComment(ctx, input.Body.CommentID, userID, input.Body.Content)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, huma.Error404NotFound("Comment for user not found")
	}

	pubsub.CommentsPubSub.Publish(
		pubsub.CommentsPubSubKey(res.PostID, res.Page, res.ParentCommentID),
		res.Comment,
	)

	return &UpdateCommentOutput{Body: res}, nil
}

type StreamCommentUpdatesInput struct {
	PostID          int64 `path:"post_id"`
	Page            int   `query:"page"`
	ParentCommentID int64 `query:"parent_comment_id" default:"-1"`
}

type CommentResync struct{}

func StreamCommentUpdates(ctx context.Context, input *StreamCommentUpdatesInput, send sse.Sender) {
	var parentCommentID *int64
	if input.ParentCommentID != -1 {
		parentCommentID = new(input.ParentCommentID)
	}

	c, unsubscribe := pubsub.CommentsPubSub.Subscribe(pubsub.CommentsPubSubKey(input.PostID, input.Page, parentCommentID))
	defer unsubscribe()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := send.Comment("keep-alive"); err != nil {
				return
			}
		case ev := <-c:
			if ev.IsResync() {
				if err := send.Data((*CommentResync)(nil)); err != nil {
					return
				}
			} else if err := send.Data(ev.Value()); err != nil {
				return
			}
		}
	}

}
