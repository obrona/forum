package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"backend_go/db"
	"backend_go/utils"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
)

type currentUserKey struct{}

func AuthJWT(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		unauthorized := func(message string) {
			ctx.SetHeader("WWW-Authenticate", "Bearer")
			huma.WriteErr(api, ctx, http.StatusUnauthorized, message)
		}

		fields := strings.Fields(ctx.Header("Authorization"))
		if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
			unauthorized("expected a bearer token")
			return
		}

		userID, issuedAt, err := utils.DecodeToken(fields[1])
		if errors.Is(err, utils.ErrMissingJWTSecret) {
			huma.WriteErr(api, ctx, http.StatusInternalServerError, "authentication unavailable")
			return
		}
		if err != nil {
			unauthorized("invalid or expired token")
			return
		}

		user, err := db.FetchUserByID(ctx.Context(), userID)
		if errors.Is(err, pgx.ErrNoRows) {
			unauthorized("invalid token")
			return
		}
		if err != nil {
			huma.WriteErr(api, ctx, http.StatusInternalServerError, "failed to fetch user")
			return
		}

		// JWT issue times have whole-second precision.
		if user.UpdatedAt.Truncate(time.Second).After(issuedAt) {
			unauthorized("token revoked")
			return
		}

		next(huma.WithValue(ctx, currentUserKey{}, user))
	}
}

func currentUser(ctx context.Context) db.FetchUserByIDResult {
	return ctx.Value(currentUserKey{}).(db.FetchUserByIDResult)
}
