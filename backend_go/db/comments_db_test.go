package db

import (
	"context"
	"testing"
	"time"
)

func setupCommentTest(t *testing.T) (postID, userID int64) {
	t.Helper()
	alice, _ := setupUserTest(t)
	user := createTestUser(t, alice)
	ctx := t.Context()
	post, err := CreatePost(ctx, createTestTopic(t), user.ID, "test post")
	if err != nil {
		t.Fatal(err)
	}
	postID = post.Post.ID
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(ctx, "DELETE FROM comments WHERE post_id = $1", postID); err != nil {
			t.Errorf("clean up comments: %v", err)
		}
	})
	return postID, user.ID
}

func TestCreateComment(t *testing.T) {
	postID, userID := setupCommentTest(t)
	got, err := CreateComment(t.Context(), postID, nil, userID, "hello")
	if err != nil {
		t.Fatal(err)
	}
	if got.Comment.ID <= 0 || got.Comment.PostID != postID || got.Comment.Content != "hello" {
		t.Fatalf("unexpected comment: %+v", got.Comment)
	}
}

func TestGetComments(t *testing.T) {
	postID, userID := setupCommentTest(t)
	created, err := CreateComment(t.Context(), postID, nil, userID, "hello")
	if err != nil {
		t.Fatal(err)
	}

	got, err := GetComments(t.Context(), postID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Comments) != 1 || got.Comments[0].ID != created.Comment.ID {
		t.Fatalf("unexpected comments: %+v", got.Comments)
	}
}

func TestUpdateComment(t *testing.T) {
	postID, userID := setupCommentTest(t)
	created, err := CreateComment(t.Context(), postID, nil, userID, "hello")
	if err != nil {
		t.Fatal(err)
	}

	got, err := UpdateComment(t.Context(), created.Comment.ID, userID, "edited")
	if err != nil {
		t.Fatal(err)
	}
	if got.Comment.ID != created.Comment.ID || got.Comment.Content != "edited" {
		t.Fatalf("unexpected updated comment: %+v", got.Comment)
	}
}
