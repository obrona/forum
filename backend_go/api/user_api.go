package api

import (
	"backend_go/db"
	"backend_go/utils"
	"context"
	"errors"
	"log"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
)

func userResponse(id int64, username, email string) (*SignUpOutput, error) {
	token, err := utils.CreateToken(id)
	if err != nil {
		log.Printf("create token: %v", err)
		return nil, huma.Error500InternalServerError("could not create token")
	}

	out := &SignUpOutput{}
	out.Body.ID = id
	out.Body.Username = username
	out.Body.Email = email
	out.Body.Token = token

	return out, nil
}

type SignUpInput struct {
	Body struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
}

type SignUpOutput struct {
	Body struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
		Email    string `json:"email"`
		Token    string `json:"token"`
	}
}

func SignUp(ctx context.Context, input *SignUpInput) (*SignUpOutput, error) {
	err := utils.ValidateInfo(&input.Body.Username, &input.Body.Email, &input.Body.Password)
	if err != nil {
		return nil, err
	}

	user, err := db.CreateUser(ctx, input.Body.Username, input.Body.Email, utils.HashPassword(input.Body.Password))
	if errors.Is(err, db.ErrUserAlreadyExists) {
		return nil, huma.Error409Conflict("Username or email already taken")
	}
	if err != nil {
		return nil, databaseError(err)
	}

	return userResponse(user.ID, user.Username, user.Email)
}

type LoginInput struct {
	Body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
}

func Login(ctx context.Context, input *LoginInput) (*SignUpOutput, error) {
	user, err := db.FetchUserForLogin(ctx, input.Body.Username, utils.HashPassword(input.Body.Password))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, huma.Error401Unauthorized("Invalid username or password")
	}
	if err != nil {
		return nil, databaseError(err)
	}

	return userResponse(user.ID, user.Username, user.Email)
}

type RefreshTokenOutput struct {
	Body struct {
		ID        int64     `json:"id"`
		Username  string    `json:"username"`
		Email     string    `json:"email"`
		UpdatedAt time.Time `json:"updated_at"`
	}
}

func RefreshToken(ctx context.Context, _ *struct{}) (*RefreshTokenOutput, error) {
	user := currentUser(ctx)

	var out RefreshTokenOutput
	out.Body.ID = user.ID
	out.Body.Username = user.Username
	out.Body.Email = user.Email
	out.Body.UpdatedAt = user.UpdatedAt
	return &out, nil
}

type UpdateLoginInfoInput struct {
	Body struct {
		Username *string `json:"username,omitempty" nullable:"true"`
		Email    *string `json:"email,omitempty" nullable:"true"`
		Password *string `json:"password,omitempty" nullable:"true"`
	}
}

func UpdateLoginInfo(ctx context.Context, input *UpdateLoginInfoInput) (*SignUpOutput, error) {
	if err := utils.ValidateInfo(input.Body.Username, input.Body.Email, input.Body.Password); err != nil {
		return nil, err
	}

	id := currentUser(ctx).ID
	var newPasswordHash *string
	if input.Body.Password != nil {
		newPasswordHash = new(utils.HashPassword(*input.Body.Password))
	}
	user, err := db.UpdateUser(ctx, id, input.Body.Username, input.Body.Email, newPasswordHash)
	if errors.Is(err, db.ErrUserAlreadyExists) {
		return nil, huma.Error409Conflict("Username or email already taken")
	} else if errors.Is(err, pgx.ErrNoRows) {
		return nil, huma.Error404NotFound("User not found")
	}
	if err != nil {
		return nil, databaseError(err)
	}

	return userResponse(id, user.Username, user.Email)
}
