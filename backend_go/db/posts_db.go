package db

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
)

var POSTS_PER_PAGE = 10

type Post struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	UserID    int64     `json:"user_id"`
	UpdatedAt time.Time `json:"updated_at"`
	Username  string    `json:"username"`
}

type GetPostsResult struct {
	Page       int    `json:"page"`
	TotalPages int    `json:"total_pages"`
	Posts      []Post `json:"posts"`
}

func GetPosts(ctx context.Context, topicID int64, page *int) (GetPostsResult, error) {
	zero, err := initCheck[GetPostsResult]()
	if err != nil {
		return zero, err
	}

	var totalPosts int
	err = pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM posts WHERE topic_id = $1`,
		topicID,
	).Scan(&totalPosts)
	if err != nil {
		return GetPostsResult{}, err
	}

	totalPages := int(max(1, math.Ceil(float64(totalPosts)/float64(POSTS_PER_PAGE))))
	actualPage := totalPages
	if page != nil {
		actualPage = min(max(*page, 1), totalPages)
	}
	offset := (actualPage - 1) * POSTS_PER_PAGE

	rows, err := pool.Query(
		ctx,
		`
		SELECT p.id, p.content, p.user_id, p.updated_at, u.username
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.topic_id = $1
		ORDER BY p.id ASC
		LIMIT $2 OFFSET $3
		`,
		topicID, POSTS_PER_PAGE, offset,
	)
	if err != nil {
		return GetPostsResult{}, err
	}
	posts, err := pgx.CollectRows(rows, pgx.RowToStructByName[Post])
	if err != nil {
		return GetPostsResult{}, err
	}
	if posts == nil {
		posts = []Post{}
	}

	return GetPostsResult{
		actualPage,
		totalPages,
		posts,
	}, nil
}

// GetPost returns the post with the given ID or pgx.ErrNoRows if it doesn't exist.
func GetPost(ctx context.Context, postID int64) (Post, error) {
	zero, err := initCheck[Post]()
	if err != nil {
		return zero, err
	}

	rows, err := pool.Query(
		ctx,
		`
		SELECT p.id, p.content, p.user_id, p.updated_at, u.username
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = $1
		`,
		postID,
	)
	if err != nil {
		return zero, err
	}

	return pgx.CollectOneRow(rows, pgx.RowToStructByName[Post])
}

type CreatePostResult struct {
	TopicID int64 `json:"topic_id"`
	Page    int   `json:"page"`
	Post    Post  `json:"post"`
}

func CreatePost(ctx context.Context, topicID int64, userID int64, content string) (CreatePostResult, error) {
	zero, err := initCheck[CreatePostResult]()
	if err != nil {
		return zero, err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return zero, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(
		ctx,
		`
		WITH p AS (
			INSERT INTO posts (topic_id, user_id, content) VALUES ($1, $2, $3)
			RETURNING id, content, user_id, updated_at
		)
		SELECT p.id, p.content, p.user_id, p.updated_at, u.username
		FROM p
		JOIN users u
		ON p.user_id = u.id
		`,
		topicID, userID, content,
	)
	if err != nil {
		return zero, err
	}

	post, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Post])
	if err != nil {
		return zero, err
	}

	var position int
	err = tx.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM posts
		WHERE topic_id = $1 AND id <= $2
	`, topicID, post.ID).Scan(&position)
	if err != nil {
		return zero, err
	}

	if err := tx.Commit(ctx); err != nil {
		return zero, err
	}

	return CreatePostResult{
		TopicID: topicID,
		Page:    (position-1)/POSTS_PER_PAGE + 1,
		Post:    post,
	}, nil
}

type UpdatePostResult struct {
	TopicID int64 `json:"topic_id"`
	Page    int   `json:"page"`
	Post    Post  `json:"post"`
}

type Post2 struct {
	Post
	TopicID int64 `json:"topic_id"`
}

func UpdatePost(ctx context.Context, postID int64, userID int64, content string) (UpdatePostResult, error) {
	zero, err := initCheck[UpdatePostResult]()
	if err != nil {
		return zero, err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return UpdatePostResult{}, err
	}
	defer tx.Rollback(ctx)

	row, err := tx.Query(
		ctx,
		`
		WITH p AS (
			UPDATE posts SET
				content = $1, 
				updated_at = now()
			WHERE id = $2 AND user_id = $3
			RETURNING id, topic_id, content, user_id, updated_at
		)
		SELECT p.id, p.topic_id, p.content, p.user_id, p.updated_at, u.username
		FROM p
		JOIN users u
		ON p.user_id = u.id
		`,
		content, postID, userID,
	)
	if err != nil {
		return UpdatePostResult{}, err
	}

	post, err := pgx.CollectOneRow(row, pgx.RowToStructByName[Post2])
	if err != nil {
		return UpdatePostResult{}, err
	}

	var cnt int
	err = tx.QueryRow(
		ctx,
		`SELECT COUNT(*) from posts WHERE topic_id = $1 AND id <= $2`,
		post.TopicID, post.ID,
	).Scan(&cnt)
	if err != nil {
		return UpdatePostResult{}, err
	}

	if err = tx.Commit(ctx); err != nil {
		return UpdatePostResult{}, err
	}

	page := int(math.Ceil(float64(cnt) / float64(POSTS_PER_PAGE)))

	return UpdatePostResult{
		TopicID: post.TopicID,
		Page:    page,
		Post:    post.Post,
	}, nil
}

var CURSOR_POSTS_PER_PAGE = 10

type PostWithTopic struct {
	Post
	TopicID      int64  `json:"topic_id"`
	TopicContent string `json:"topic_content"`
}

type SortOrder string

const (
	Asc  SortOrder = "asc"
	Desc SortOrder = "desc"
)

type CursorGetPostsResult struct {
	NextCursor *int64          `json:"next_cursor"`
	Posts      []PostWithTopic `json:"posts"`
}

func CursorGetPosts(ctx context.Context, order SortOrder, cursor *int64, userID int64) (CursorGetPostsResult, error) {
	zero, err := initCheck[CursorGetPostsResult]()
	if err != nil {
		return zero, err
	}

	orderWord, comparison := "DESC", "<"
	if order == Asc {
		orderWord, comparison = "ASC", ">"
	}

	args := []any{userID, CURSOR_POSTS_PER_PAGE + 1}
	clause := ""
	if cursor != nil {
		clause = "AND p.id " + comparison + " $3"
		args = append(args, *cursor)
	}

	query := fmt.Sprintf(
		`
		SELECT p.id, p.topic_id, t.content AS topic_content, p.content, p.user_id, u.username, p.updated_at
		FROM posts p
		JOIN topics t
		ON p.topic_id = t.id
		JOIN users u
		ON p.user_id = u.id
		WHERE p.user_id = $1 %s
		ORDER BY p.id %s
		LIMIT $2
		`,
		clause, orderWord,
	)

	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return CursorGetPostsResult{}, err
	}

	postsWithTopic, err := pgx.CollectRows(rows, pgx.RowToStructByName[PostWithTopic])
	if err != nil {
		return CursorGetPostsResult{}, err
	}

	var nextCursor *int64
	if len(postsWithTopic) > CURSOR_POSTS_PER_PAGE {
		postsWithTopic = postsWithTopic[:CURSOR_POSTS_PER_PAGE]
		nextCursor = new(postsWithTopic[len(postsWithTopic)-1].ID)
	}

	return CursorGetPostsResult{
		NextCursor: nextCursor,
		Posts:      postsWithTopic,
	}, nil
}
