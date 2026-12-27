package api

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"testing/synctest"

	"backend_go/db"
	"backend_go/pubsub"

	"github.com/danielgtaylor/huma/v2/sse"
)

func TestCommentThread(t *testing.T) {
	f := setupPostAPI(t)
	path := fmt.Sprintf("/comments/%d", f.post.ID)
	data := userRequest(t, f.handler, "POST", "/comments", f.token, map[string]any{
		"post_id": f.post.ID, "content": "hello",
	}, 200)
	var created db.CreateCommentResult
	if err := json.Unmarshal(data, &created); err != nil {
		t.Fatal(err)
	}
	root := created.Comment
	if root.ID <= 0 || root.PostID != f.post.ID || root.UserID != f.post.UserID ||
		root.Content != "hello" || root.ParentCommentID != nil || created.Page != 1 {
		t.Fatalf("unexpected comment: %+v", created)
	}

	key := pubsub.CommentsPubSubKey(f.post.ID, 1, &root.ID)
	events, unsubscribe := pubsub.CommentsPubSub.Subscribe(key)
	defer unsubscribe()
	checkEvent := func(id int64, content string) {
		t.Helper()
		select {
		case ev := <-events:
			if ev.IsResync() || ev.Value().ID != id || ev.Value().Content != content {
				t.Fatalf("unexpected reply event: %+v", ev)
			}
		default:
			t.Fatalf("missing reply event for %q", content)
		}
	}

	data = userRequest(t, f.handler, "POST", "/comments", f.token, map[string]any{
		"post_id": f.post.ID, "parent_comment_id": root.ID, "content": "reply",
	}, 200)
	var reply db.CreateCommentResult
	if err := json.Unmarshal(data, &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Comment.ID <= 0 || reply.Comment.ParentCommentID == nil || *reply.Comment.ParentCommentID != root.ID {
		t.Fatalf("unexpected reply: %+v", reply)
	}
	checkEvent(reply.Comment.ID, "reply")

	userRequest(t, f.handler, "PATCH", "/comments", f.token, map[string]any{
		"comment_id": reply.Comment.ID, "content": "edited",
	}, 200)
	checkEvent(reply.Comment.ID, "edited")

	checkPage := func(url string, id int64, content string) {
		t.Helper()
		data := userRequest(t, f.handler, "GET", url, f.token, nil, 200)
		var page db.GetCommentsResult
		if err := json.Unmarshal(data, &page); err != nil {
			t.Fatal(err)
		}
		if page.Page != 1 || page.TotalPages != 1 || len(page.Comments) != 1 ||
			page.Comments[0].ID != id || page.Comments[0].Content != content {
			t.Fatalf("unexpected page for %s: %+v", url, page)
		}
	}
	checkPage(path, root.ID, "hello")
	checkPage(fmt.Sprintf("%s?parent_comment_id=%d&page=1", path, root.ID), reply.Comment.ID, "edited")
}

func TestCommentErrors(t *testing.T) {
	f := setupPostAPI(t)
	userRequest(t, f.handler, "POST", "/comments", f.token, map[string]any{
		"post_id": -1, "content": "missing post",
	}, 404)
	userRequest(t, f.handler, "POST", "/comments", f.token, map[string]any{
		"post_id": f.post.ID, "parent_comment_id": -1, "content": "missing parent",
	}, 404)
	userRequest(t, f.handler, "PATCH", "/comments", f.token, map[string]any{
		"comment_id": -1, "content": "missing comment",
	}, 404)
	userRequest(t, f.handler, "GET", "/comments/1/stream", f.token, nil, 422)
}

func TestCommentsRequireAuth(t *testing.T) {
	handler := InitAPI()
	userRequest(t, handler, "GET", "/comments/1", "", nil, 401)
	userRequest(t, handler, "GET", "/comments/1/stream?page=1", "", nil, 401)
	userRequest(t, handler, "GET", "/comments-post/1/stream", "", nil, 401)
}

func TestCommentStreams(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var comments, posts []sse.Message
		input := &StreamCommentUpdatesInput{PostID: 1, Page: 2, ParentCommentID: 3}
		go StreamCommentUpdates(ctx, input, func(msg sse.Message) error {
			comments = append(comments, msg)
			return nil
		})
		go StreamCommentPostUpdates(ctx, &StreamCommentPostUpdatesInput{PostID: 1}, func(msg sse.Message) error {
			posts = append(posts, msg)
			return nil
		})
		synctest.Wait()

		reply := db.Comment{ID: 4, PostID: 1, ParentCommentID: &input.ParentCommentID}
		post := db.Post{ID: 1, Content: "edited"}
		pubsub.CommentsPubSub.Publish(pubsub.CommentsPubSubKey(1, 2, nil), db.Comment{})
		pubsub.CommentsPubSub.Publish(pubsub.CommentsPubSubKey(1, 2, reply.ParentCommentID), reply)
		pubsub.SinglePostPubSub.Publish(2, db.Post{ID: 2})
		pubsub.SinglePostPubSub.Publish(1, post)
		synctest.Wait()
		if len(comments) != 1 || comments[0].Data != reply {
			t.Errorf("unexpected comment updates: %v", comments)
		}
		if len(posts) != 1 || posts[0].Data != post {
			t.Errorf("unexpected post updates: %v", posts)
		}
	})
}
