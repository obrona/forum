package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend_go/db"
	"backend_go/utils"

	"github.com/jackc/pgx/v5"
)

func setupUserAPI(t *testing.T) (http.Handler, string) {
	t.Helper()
	const url = "postgresql:///forum_test"
	t.Setenv("DATABASE_URL", url)
	t.Setenv("JWT_SECRET_KEY", rand.Text()+rand.Text())
	if err := db.InitDB(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.CloseDB)

	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	name := "api_" + rand.Text()
	// Register cleanup before the first request. t.Context() is canceled by cleanup time.
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		defer conn.Close(ctx)
		if _, err := conn.Exec(ctx, "DELETE FROM users WHERE username = $1", name); err != nil {
			t.Errorf("clean up user %s: %v", name, err)
		}
	})
	return InitAPI(), name
}

func postUser(t *testing.T, handler http.Handler, path string, body map[string]string, wantStatus int) int64 {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != wantStatus {
		t.Fatalf("POST %s: got %d, want %d", path, res.Code, wantStatus)
	}
	if wantStatus != http.StatusOK {
		return 0
	}

	var out SignUpOutput
	if err := json.Unmarshal(res.Body.Bytes(), &out.Body); err != nil {
		t.Fatal(err)
	}
	user := out.Body
	if user.ID <= 0 || user.Username != body["username"] || user.Email != body["username"]+"@example.com" {
		t.Fatalf("POST %s returned incorrect user details", path)
	}
	id, _, err := utils.DecodeToken(user.Token)
	if err != nil || id != user.ID {
		t.Fatalf("POST %s: token user ID %d, want %d, error %v", path, id, user.ID, err)
	}
	return user.ID
}

func TestSignUp(t *testing.T) {
	handler, name := setupUserAPI(t)
	body := map[string]string{"username": name, "email": name + "@example.com", "password": "secret"}
	id := postUser(t, handler, "/signup", body, http.StatusOK)
	stored, err := db.FetchUserByID(t.Context(), id)
	if err != nil || stored.Username != name || stored.Email != body["email"] {
		t.Fatalf("unexpected stored user: %+v, error %v", stored, err)
	}
	postUser(t, handler, "/signup", body, http.StatusConflict)
}

func TestSignUpInvalidEmail(t *testing.T) {
	handler, name := setupUserAPI(t)
	body := map[string]string{"username": name, "email": "invalid", "password": "secret"}
	postUser(t, handler, "/signup", body, http.StatusUnprocessableEntity)
}

func TestLogin(t *testing.T) {
	handler, name := setupUserAPI(t)
	body := map[string]string{"username": name, "email": name + "@example.com", "password": "secret"}
	id := postUser(t, handler, "/signup", body, http.StatusOK)
	delete(body, "email")
	if got := postUser(t, handler, "/login", body, http.StatusOK); got != id {
		t.Fatalf("login returned user ID %d, want %d", got, id)
	}
	body["password"] = "wrong"
	postUser(t, handler, "/login", body, http.StatusUnauthorized)
}
