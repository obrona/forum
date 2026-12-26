package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

var COMMENTS_PER_PAGE = 10

type Comment struct {
	ID              int64     `json:"id"`
	PostID          int64     `json:"post_id"`
	ParentCommentID *int64    `json:"parent_comment_id"`
	Content         string    `json:"content"`
	UpdatedAt       time.Time `json:"updated_at"`
	UserID          int64     `json:"user_id"`
	Username        string    `json:"username"`
}

type GetCommentsResult struct {
	Page       int       `json:"page"`
	TotalPages int       `json:"total_pages"`
	Comments   []Comment `json:"comments"`
}

func GetComments(ctx context.Context, postID int64, parentCommentID *int64, page *int) (GetCommentsResult, error) {
	zero, err := initCheck[GetCommentsResult]()
	if err != nil {
		return zero, err
	}

	var totalComments int
	err = pool.QueryRow(
		ctx,
		`
		SELECT COUNT(*) FROM comments
		WHERE post_id = $1 AND parent_comment_id IS NOT DISTINCT FROM $2
		`,
		postID, parentCommentID,
	).Scan(&totalComments)
	if err != nil {
		return GetCommentsResult{}, err
	}

	totalPages := max(1, (totalComments+COMMENTS_PER_PAGE-1)/COMMENTS_PER_PAGE)
	currentPage := totalPages
	if page != nil {
		currentPage = max(1, min(*page, currentPage))
	}

	rows, err := pool.Query(
		ctx,
		`
		SELECT c.id, c.post_id, c.parent_comment_id, c.content, c.updated_at, c.user_id, u.username
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = $1 AND c.parent_comment_id IS NOT DISTINCT FROM $2
		ORDER BY c.id ASC
		OFFSET $3
		LIMIT $4
		`,
		postID, parentCommentID, (currentPage-1)*COMMENTS_PER_PAGE, COMMENTS_PER_PAGE,
	)
	if err != nil {
		return GetCommentsResult{}, err
	}

	comments, err := pgx.CollectRows(rows, pgx.RowToStructByName[Comment])
	if err != nil {
		return GetCommentsResult{}, err
	}

	return GetCommentsResult{
		Page:       currentPage,
		TotalPages: totalPages,
		Comments:   comments,
	}, nil
}

type CreateCommentResult struct {
	PostID          int64   `json:"post_id"`
	ParentCommentID *int64  `json:"parent_comment_id"`
	Page            int     `json:"page"`
	Comment         Comment `json:"comment"`
}

func CreateComment(
	ctx context.Context,
	postID int64,
	parentCommentID *int64,
	userID int64,
	content string,
) (CreateCommentResult, error) {
	zero, err := initCheck[CreateCommentResult]()
	if err != nil {
		return zero, err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return CreateCommentResult{}, err
	}
	defer tx.Rollback(ctx)

	row, err := tx.Query(
		ctx,
		`
		With c as (
                INSERT INTO comments (post_id, parent_comment_id, user_id, content) VALUES ($1, $2, $3, $4)
                RETURNING id, post_id, parent_comment_id, content, user_id, updated_at
		)
		SELECT c.id, c.post_id, c.parent_comment_id, c.content, c.user_id, c.updated_at, u.username
		FROM c
		JOIN users u
			ON c.user_id = u.id
		`,
		postID, parentCommentID, userID, content,
	)

	if err != nil {
		return CreateCommentResult{}, err
	}

	comment, err := pgx.CollectOneRow(row, pgx.RowToStructByName[Comment])
	if err != nil {
		return CreateCommentResult{}, err
	}

	var cnt int
	err = tx.QueryRow(
		ctx,
		`
		SELECT COUNT(*)
		FROM comments c
		WHERE c.post_id = $1
			AND c.parent_comment_id IS NOT DISTINCT FROM $2
			AND c.id <= $3
		`,
		postID, parentCommentID, comment.ID,
	).Scan(&cnt)
	if err != nil {
		return CreateCommentResult{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return CreateCommentResult{}, err
	}

	page := (cnt + COMMENTS_PER_PAGE - 1) / COMMENTS_PER_PAGE

	return CreateCommentResult{
		PostID:          postID,
		ParentCommentID: parentCommentID,
		Page:            page,
		Comment:         comment,
	}, nil
}

type UpdateCommentResult struct {
	PostID          int64   `json:"post_id"`
	ParentCommentID *int64  `json:"parent_comment_id"`
	Page            int     `json:"page"`
	Comment         Comment `json:"comment"`
}

func UpdateComment(
	ctx context.Context,
	commentID int64,
	userID int64,
	content string,
) (UpdateCommentResult, error) {
	zero, err := initCheck[UpdateCommentResult]()
	if err != nil {
		return zero, err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return UpdateCommentResult{}, err
	}
	defer tx.Rollback(ctx)

	row, err := tx.Query(
		ctx,
		`
		WITH c AS (
			UPDATE comments SET
				content = $1,
				updated_at = now()
			WHERE id = $2 AND user_id = $3
			RETURNING id, post_id, parent_comment_id, content, updated_at, user_id
		)
		SELECT c.id, c.post_id, c.parent_comment_id, c.content, c.updated_at, c.user_id, u.username
		FROM c
		JOIN users u
			ON c.user_id = u.id
		`,
		content, commentID, userID,
	)
	if err != nil {
		return UpdateCommentResult{}, err
	}

	comment, err := pgx.CollectOneRow(row, pgx.RowToStructByName[Comment])
	if err != nil {
		return UpdateCommentResult{}, err
	}

	var cnt int
	err = tx.QueryRow(
		ctx,
		`
		SELECT COUNT(*)
		FROM comments c
		WHERE c.post_id = $1
			AND c.parent_comment_id IS NOT DISTINCT FROM $2
			AND c.id <= $3
		`,
		comment.PostID, comment.ParentCommentID, comment.ID,
	).Scan(&cnt)
	if err != nil {
		return UpdateCommentResult{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return UpdateCommentResult{}, err
	}

	page := (cnt + COMMENTS_PER_PAGE - 1) / COMMENTS_PER_PAGE

	return UpdateCommentResult{
		PostID:          comment.PostID,
		ParentCommentID: comment.ParentCommentID,
		Page:            page,
		Comment:         comment,
	}, nil
}
