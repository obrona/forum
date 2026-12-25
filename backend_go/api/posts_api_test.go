package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"testing"

	"backend_go/db"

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

func TestGetAllTopics(t *testing.T) {
	f := setupPostAPI(t)
	data := userRequest(t, f.handler, "GET", "/topics", f.token, nil, 200)
	var topics []db.Topic
	if err := json.Unmarshal(data, &topics); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(topics, f.topic) {
		t.Error("missing test topic")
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
