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
