package api

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"backend_go/db"
	"backend_go/pubsub"

	"github.com/danielgtaylor/huma/v2/sse"
	"github.com/jackc/pgx/v5"
)

type postFixture struct {
	handler http.Handler
	token   string
	topic   db.Topic
	post    db.Post
}

func setupPostAPI(t *testing.T) postFixture {
	t.Helper()
	handler, name := setupUserAPI(t)
	user := postUser(t, handler, "/signup", map[string]string{
		"username": name, "email": name + "@example.com", "password": "secret",
	}, 200).Body

	conn, err := pgx.Connect(t.Context(), os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })

	topic := db.Topic{Content: name}
	err = conn.QueryRow(t.Context(), "INSERT INTO topics (content) VALUES ($1) RETURNING id", name).Scan(&topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx := context.Background()
		if _, err := conn.Exec(ctx, "DELETE FROM comments USING posts WHERE comments.post_id = posts.id AND posts.topic_id = $1", topic.ID); err != nil {
			t.Error(err)
		}
		if _, err := conn.Exec(ctx, "DELETE FROM posts WHERE topic_id = $1", topic.ID); err != nil {
			t.Error(err)
		}
		if _, err := conn.Exec(ctx, "DELETE FROM topics WHERE id = $1", topic.ID); err != nil {
			t.Error(err)
		}
	})

	created, err := db.CreatePost(t.Context(), topic.ID, user.ID, "hello")
	if err != nil {
		t.Fatal(err)
	}
	return postFixture{handler, user.Token, topic, created.Post}
}

func TestPostStream(t *testing.T) {
	f := setupPostAPI(t)
	server := httptest.NewServer(f.handler)
	defer server.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	url := fmt.Sprintf("%s/posts/%d/stream?page=1", server.URL, f.topic.ID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+f.token)
	res, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("unexpected stream response: %s %s", res.Status, res.Header.Get("Content-Type"))
	}

	// Huma flushes headers before the handler subscribes, so retry until we receive an event.
	go func() {
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				pubsub.PostsPubSub.Publish(pubsub.PostsPubSubKey(f.topic.ID, 1), f.post)
			}
		}
	}()

	scanner := bufio.NewScanner(res.Body)
	if !scanner.Scan() || scanner.Text() != "event: update" {
		t.Fatalf("expected update, got %q (error %v)", scanner.Text(), scanner.Err())
	}
	want, err := json.Marshal(f.post)
	if err != nil {
		t.Fatal(err)
	}
	if !scanner.Scan() || scanner.Text() != "data: "+string(want) {
		t.Fatalf("unexpected post data: %q (error %v)", scanner.Text(), scanner.Err())
	}
}

func TestGetPosts(t *testing.T) {
	f := setupPostAPI(t)
	path := fmt.Sprintf("/posts/%d", f.topic.ID)
	data := userRequest(t, f.handler, "GET", path, f.token, nil, 200)
	var page db.GetPostsResult
	if err := json.Unmarshal(data, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Posts) != 1 || page.Posts[0].ID != f.post.ID {
		t.Errorf("unexpected posts: %v", page.Posts)
	}
}

func TestCursorGetPosts(t *testing.T) {
	f := setupPostAPI(t)
	const path = "/my-posts/cursor"
	userRequest(t, f.handler, "GET", path, "", nil, http.StatusUnauthorized)
	userRequest(t, f.handler, "GET", path+"?order=invalid", f.token, nil, http.StatusUnprocessableEntity)

	ids := []int64{f.post.ID}
	for range db.CURSOR_POSTS_PER_PAGE {
		created, err := db.CreatePost(t.Context(), f.topic.ID, f.post.UserID, "more")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, created.Post.ID)
	}

	get := func(query string) db.CursorGetPostsResult {
		t.Helper()
		data := userRequest(t, f.handler, "GET", path+query, f.token, nil, http.StatusOK)
		var page db.CursorGetPostsResult
		if err := json.Unmarshal(data, &page); err != nil {
			t.Fatal(err)
		}
		return page
	}

	first := get("")
	if len(first.Posts) != db.CURSOR_POSTS_PER_PAGE || first.Posts[0].ID != ids[len(ids)-1] ||
		first.NextCursor == nil || *first.NextCursor != ids[1] {
		t.Fatalf("unexpected newest-first page: %+v", first)
	}
	last := get(fmt.Sprintf("?cursor=%d", *first.NextCursor))
	if len(last.Posts) != 1 || last.Posts[0].ID != f.post.ID || last.NextCursor != nil {
		t.Fatalf("unexpected last page: %+v", last)
	}
	oldest := get("?order=asc")
	if len(oldest.Posts) == 0 || oldest.Posts[0].ID != f.post.ID || oldest.Posts[0].TopicContent != f.topic.Content {
		t.Fatalf("unexpected oldest-first page: %+v", oldest)
	}
}

func TestGetPost(t *testing.T) {
	f := setupPostAPI(t)
	path := fmt.Sprintf("/post/%d", f.post.ID)
	data := userRequest(t, f.handler, "GET", path, f.token, nil, 200)
	var post db.Post
	if err := json.Unmarshal(data, &post); err != nil {
		t.Fatal(err)
	}
	if post.ID != f.post.ID || post.Content != "hello" {
		t.Errorf("unexpected post: %v", post)
	}
}

func TestCreatePost(t *testing.T) {
	f := setupPostAPI(t)
	data := userRequest(t, f.handler, "POST", "/posts", f.token, map[string]any{
		"topic_id": f.topic.ID, "content": "new post",
	}, 200)
	var created db.CreatePostResult
	if err := json.Unmarshal(data, &created); err != nil {
		t.Fatal(err)
	}
	if created.Post.ID == 0 || created.Post.Content != "new post" {
		t.Errorf("unexpected post: %v", created.Post)
	}
}

func TestUpdatePost(t *testing.T) {
	f := setupPostAPI(t)
	userRequest(t, f.handler, "PATCH", "/posts", f.token, map[string]any{
		"post_id": f.post.ID, "content": "edited",
	}, 200)
	post, err := db.GetPost(t.Context(), f.post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if post.Content != "edited" {
		t.Errorf("got %q, want edited", post.Content)
	}
}

func TestPostRequiresAuth(t *testing.T) {
	userRequest(t, InitAPI(), "GET", "/post/1", "", nil, 401)
}

func TestStreamPostUpdates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		input := &StreamPostUpdatesInput{TopicID: 1, Page: 2}
		key := pubsub.PostsPubSubKey(input.TopicID, input.Page)
		var messages []sse.Message
		done := make(chan struct{})
		go func() {
			defer close(done)
			StreamPostUpdates(ctx, input, func(msg sse.Message) error {
				messages = append(messages, msg)
				return nil
			})
		}()
		synctest.Wait()
		post := db.Post{ID: 42}
		pubsub.PostsPubSub.Publish(key, post)
		synctest.Wait()
		if len(messages) != 1 || messages[0].Data != post {
			t.Fatalf("unexpected update: %v", messages)
		}
		time.Sleep(15 * time.Second)
		synctest.Wait()
		if len(messages) != 2 || messages[1].Comment == "" {
			t.Fatalf("missing heartbeat: %v", messages)
		}
		cancel()
		<-done
	})
}

func TestStreamPostUpdatesOverflow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		input := &StreamPostUpdatesInput{TopicID: 3, Page: 1}
		key := pubsub.PostsPubSubKey(input.TopicID, input.Page)
		// Block delivery while the subscriber queue fills up.
		messages := make(chan sse.Message)
		go func() {
			defer close(messages)
			StreamPostUpdates(t.Context(), input, func(msg sse.Message) error {
				messages <- msg
				if _, ok := msg.Data.(*PostResync); ok {
					return context.Canceled
				}
				return nil
			})
		}()
		synctest.Wait()
		pubsub.PostsPubSub.Publish(key, db.Post{ID: 1})
		synctest.Wait()
		for range 21 {
			pubsub.PostsPubSub.Publish(key, db.Post{})
		}
		<-messages
		if msg := <-messages; msg.Data != (*PostResync)(nil) {
			t.Fatalf("expected resync, got %v", msg)
		}
		if _, ok := <-messages; ok {
			t.Fatal("stream continued after send failed")
		}
	})
}

func TestPostStreamRequiresAuthAndPage(t *testing.T) {
	f := setupPostAPI(t)
	userRequest(t, f.handler, "GET", "/posts/1/stream?page=1", "", nil, 401)
	userRequest(t, f.handler, "GET", "/posts/1/stream", f.token, nil, 422)
}
