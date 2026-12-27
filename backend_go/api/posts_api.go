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

type GetPostsInput struct {
	Page    int   `query:"page" default:"-1"`
	TopicID int64 `path:"topic_id"`
}

type GetPostsOutput struct {
	Body db.GetPostsResult
}

func GetPosts(ctx context.Context, input *GetPostsInput) (*GetPostsOutput, error) {
	var page *int
	if input.Page != -1 {
		page = &input.Page
	}

	res, err := db.GetPosts(ctx, input.TopicID, page)
	if err != nil {
		return nil, databaseError(err)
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
		return nil, databaseError(err)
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
	userID := currentUser(ctx).ID

	out, err := db.CreatePost(ctx, input.Body.TopicID, userID, input.Body.Content)
	if err != nil {
		return nil, databaseError(err)
	}

	key := pubsub.PostsPubSubKey(out.TopicID, out.Page)
	pubsub.PostsPubSub.Publish(key, out.Post)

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
	userID := currentUser(ctx).ID

	out, err := db.UpdatePost(ctx, input.Body.PostID, userID, input.Body.Content)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, huma.Error404NotFound("Post not found")
	} else if err != nil {
		return nil, databaseError(err)
	}

	key := pubsub.PostsPubSubKey(out.TopicID, out.Page)
	pubsub.PostsPubSub.Publish(key, out.Post)
	pubsub.SinglePostPubSub.Publish(out.Post.ID, out.Post)

	return &UpdatePostOutput{Body: out}, nil
}

type StreamPostUpdatesInput struct {
	TopicID int64 `path:"topic_id"`
	Page    int   `query:"page" required:"true"`
}

// Huma maps db.Post to "update" and PostResync to "resync" at registration.
type PostResync struct{}

func StreamPostUpdates(ctx context.Context, input *StreamPostUpdatesInput, send sse.Sender) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	key := pubsub.PostsPubSubKey(input.TopicID, input.Page)
	events, unsubscribe := pubsub.PostsPubSub.Subscribe(key)
	defer unsubscribe()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := send.Comment("keep-alive"); err != nil {
				return
			}
		case ev, ok := <-events:
			if !ok {
				return
			}
			if ev.IsResync() {
				// A typed nil selects the resync event while encoding its data as null.
				if err := send.Data((*PostResync)(nil)); err != nil {
					return
				}
			} else if err := send.Data(ev.Value()); err != nil {
				return
			}
		}
	}
}

type CursorGetPostsInput struct {
	Order  db.SortOrder `query:"order" enum:"asc,desc" default:"desc"`
	Cursor int64        `query:"cursor" default:"-1"`
}

type CursorGetPostsOutput struct {
	Body db.CursorGetPostsResult
}

func CursorGetPosts(ctx context.Context, input *CursorGetPostsInput) (*CursorGetPostsOutput, error) {
	userID := currentUser(ctx).ID

	var cursor *int64
	if input.Cursor != -1 {
		cursor = new(input.Cursor)
	}

	out, err := db.CursorGetPosts(ctx, input.Order, cursor, userID)
	if err != nil {
		return nil, err
	}

	return &CursorGetPostsOutput{Body: out}, nil
}
