package db

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func createTestTopic(t *testing.T) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(t.Context(),
		"INSERT INTO topics (content) VALUES ($1) RETURNING id", "topic_"+rand.Text(),
	).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(ctx, "DELETE FROM posts WHERE topic_id = $1", id); err != nil {
			t.Errorf("clean up test posts: %v", err)
		}
		if _, err := pool.Exec(ctx, "DELETE FROM topics WHERE id = $1", id); err != nil {
			t.Errorf("clean up test topic: %v", err)
		}
	})
	return id
}

func TestCreatePostAndGetPost(t *testing.T) {
	alice, _ := setupUserTest(t)
	user := createTestUser(t, alice)
	topicID := createTestTopic(t)

	created, err := CreatePost(t.Context(), topicID, user.ID, "hello")
	if err != nil {
		t.Fatal(err)
	}
	post := created.Post
	if created.TopicID != topicID || created.Page != 1 || post.ID <= 0 ||
		post.UserID != user.ID || post.Username != alice || post.Content != "hello" || post.UpdatedAt.IsZero() {
		t.Fatalf("unexpected CreatePost result: %+v", created)
	}

	got, err := GetPost(t.Context(), post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got != post {
		t.Fatalf("GetPost returned %+v, want %+v", got, post)
	}
}

func TestGetPostMissing(t *testing.T) {
	setupUserTest(t)
	if _, err := GetPost(t.Context(), -1); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("GetPost returned %v, want pgx.ErrNoRows", err)
	}
}

func TestGetPosts(t *testing.T) {
	alice, _ := setupUserTest(t)
	user := createTestUser(t, alice)
	topicID := createTestTopic(t)
	otherID := createTestTopic(t)

	empty, err := GetPosts(t.Context(), topicID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Page != 1 || empty.TotalPages != 1 || empty.Posts == nil || len(empty.Posts) != 0 {
		t.Fatalf("unexpected empty page: %+v", empty)
	}

	var posts []Post
	for i := 0; i <= POSTS_PER_PAGE; i++ {
		created, err := CreatePost(t.Context(), topicID, user.ID, fmt.Sprintf("post %d", i))
		if err != nil {
			t.Fatal(err)
		}
		if want := i/POSTS_PER_PAGE + 1; created.Page != want {
			t.Fatalf("post %d landed on page %d, want %d", i, created.Page, want)
		}
		posts = append(posts, created.Post)
	}
	other, err := CreatePost(t.Context(), otherID, user.ID, "other topic")
	if err != nil {
		t.Fatal(err)
	}
	if other.Page != 1 || other.TopicID != otherID {
		t.Fatalf("unexpected post in other topic: %+v", other)
	}

	checkPage := func(page *int, wantPage int, wantPosts []Post) {
		t.Helper()
		got, err := GetPosts(t.Context(), topicID, page)
		if err != nil {
			t.Fatal(err)
		}
		if got.Page != wantPage || got.TotalPages != 2 || !slices.Equal(got.Posts, wantPosts) {
			t.Fatalf("GetPosts returned %+v, want page %d of 2 with posts %+v", got, wantPage, wantPosts)
		}
	}
	low, second, high := 0, 2, 99
	checkPage(nil, 2, posts[POSTS_PER_PAGE:])
	checkPage(&low, 1, posts[:POSTS_PER_PAGE])
	checkPage(&second, 2, posts[POSTS_PER_PAGE:])
	checkPage(&high, 2, posts[POSTS_PER_PAGE:])
}

func TestUpdatePost(t *testing.T) {
	alice, bob := setupUserTest(t)
	owner := createTestUser(t, alice)
	other := createTestUser(t, bob)
	topicID := createTestTopic(t)

	created, err := CreatePost(t.Context(), topicID, owner.ID, "original")
	if err != nil {
		t.Fatal(err)
	}
	id := created.Post.ID
	updated, err := UpdatePost(t.Context(), id, owner.ID, "edited")
	if err != nil {
		t.Fatal(err)
	}
	post := updated.Post
	if updated.TopicID != topicID || updated.Page != 1 || post.ID != id ||
		post.UserID != owner.ID || post.Username != alice || post.Content != "edited" || post.UpdatedAt.IsZero() {
		t.Fatalf("unexpected UpdatePost result: %+v", updated)
	}

	if _, err := UpdatePost(t.Context(), id, other.ID, "unauthorized"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("non-owner update returned %v, want pgx.ErrNoRows", err)
	}
	got, err := GetPost(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got != post {
		t.Fatalf("stored post is %+v, want %+v", got, post)
	}
}

func TestCursorGetPostsSinglePost(t *testing.T) {
	alice, _ := setupUserTest(t)
	user := createTestUser(t, alice)
	topicID := createTestTopic(t)
	ctx := t.Context()
	created, err := CreatePost(ctx, topicID, user.ID, "hello")
	if err != nil {
		t.Fatal(err)
	}

	first, err := CursorGetPosts(ctx, Desc, nil, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Posts) != 1 || first.Posts[0].Post != created.Post || first.NextCursor != nil {
		t.Fatalf("expected just post %d and no next cursor, got %+v", created.Post.ID, first)
	}

	after, err := CursorGetPosts(ctx, Desc, &created.Post.ID, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Posts) != 0 || after.NextCursor != nil {
		t.Fatalf("expected an empty page after the only post, got %+v", after)
	}
}

func TestCursorGetPosts(t *testing.T) {
	alice, bob := setupUserTest(t)
	user := createTestUser(t, alice)
	other := createTestUser(t, bob)
	topicID := createTestTopic(t)
	ctx := t.Context()

	var want []Post
	for range 2 * CURSOR_POSTS_PER_PAGE {
		created, err := CreatePost(ctx, topicID, user.ID, "hello")
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, created.Post)
	}
	if _, err := CreatePost(ctx, topicID, other.ID, "other user"); err != nil {
		t.Fatal(err)
	}

	for _, order := range []SortOrder{Asc, Desc} {
		if order == Desc {
			slices.Reverse(want)
		}
		var cursor *int64
		for page := range 2 {
			got, err := CursorGetPosts(ctx, order, cursor, user.ID)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Posts) != CURSOR_POSTS_PER_PAGE {
				t.Fatalf("%s page %d returned %d posts", order, page+1, len(got.Posts))
			}
			for i, post := range got.Posts {
				expected := want[page*CURSOR_POSTS_PER_PAGE+i]
				if post.Post != expected || post.TopicID != topicID || post.TopicContent == "" {
					t.Fatalf("%s page %d got %+v, want %+v in topic %d", order, page+1, post, expected, topicID)
				}
			}
			cursor = got.NextCursor
			if page == 0 && (cursor == nil || *cursor != want[CURSOR_POSTS_PER_PAGE-1].ID) {
				t.Fatalf("%s first page should use the last returned ID as cursor", order)
			}
			if page == 1 && cursor != nil {
				t.Fatalf("%s last page returned cursor %d", order, *cursor)
			}
		}
	}
}
