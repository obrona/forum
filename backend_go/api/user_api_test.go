package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"backend_go/db"
	"backend_go/testutil"
	"backend_go/utils"

	"github.com/jackc/pgx/v5"
)

func setupUserAPI(t *testing.T) (http.Handler, string) {
	t.Helper()
	// Use a fresh secret unless .env.test supplies one.
	t.Setenv("JWT_SECRET_KEY", rand.Text()+rand.Text())
	testutil.LoadEnv(t)
	if err := db.InitDB(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.CloseDB)

	conn, err := pgx.Connect(t.Context(), os.Getenv("DATABASE_URL"))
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

func userRequest(t *testing.T, handler http.Handler, method, path, token string, body any, wantStatus int) []byte {
	t.Helper()
	var data []byte
	if body != nil {
		var err error
		data, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequestWithContext(t.Context(), method, path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != wantStatus {
		t.Fatalf("%s %s: got %d, want %d", method, path, res.Code, wantStatus)
	}
	return res.Body.Bytes()
}

func postUser(t *testing.T, handler http.Handler, path string, body map[string]string, wantStatus int) *UserOutput {
	t.Helper()
	data := userRequest(t, handler, http.MethodPost, path, "", body, wantStatus)
	if wantStatus != http.StatusOK {
		return nil
	}

	var out UserOutput
	if err := json.Unmarshal(data, &out.Body); err != nil {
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
	return &out
}

func TestSignUp(t *testing.T) {
	handler, name := setupUserAPI(t)
	body := map[string]string{"username": name, "email": name + "@example.com", "password": "secret"}
	id := postUser(t, handler, "/signup", body, http.StatusOK).Body.ID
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
	id := postUser(t, handler, "/signup", body, http.StatusOK).Body.ID
	delete(body, "email")
	if got := postUser(t, handler, "/login", body, http.StatusOK).Body.ID; got != id {
		t.Fatalf("login returned user ID %d, want %d", got, id)
	}
	body["password"] = "wrong"
	postUser(t, handler, "/login", body, http.StatusUnauthorized)
}

func TestRefreshToken(t *testing.T) {
	handler, name := setupUserAPI(t)
	userRequest(t, handler, http.MethodGet, "/refresh-token", "", nil, http.StatusUnauthorized)
	userRequest(t, handler, http.MethodGet, "/refresh-token", "invalid", nil, http.StatusUnauthorized)

	body := map[string]string{"username": name, "email": name + "@example.com", "password": "secret"}
	user := postUser(t, handler, "/signup", body, http.StatusOK).Body
	data := userRequest(t, handler, http.MethodGet, "/refresh-token", user.Token, nil, http.StatusOK)
	var response struct {
		ID        int64     `json:"id"`
		Username  string    `json:"username"`
		Email     string    `json:"email"`
		UpdatedAt time.Time `json:"updated_at"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatal(err)
	}
	if response.ID != user.ID || response.Username != name || response.Email != user.Email {
		t.Fatalf("unexpected refreshed user: %+v", response)
	}
	stored, err := db.FetchUserByID(t.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !response.UpdatedAt.Equal(stored.UpdatedAt) {
		t.Fatalf("updated_at = %v, want %v", response.UpdatedAt, stored.UpdatedAt)
	}
}

func TestUpdateLoginInfo(t *testing.T) {
	handler, name := setupUserAPI(t)
	body := map[string]string{"username": name, "email": name + "@example.com", "password": "secret"}
	user := postUser(t, handler, "/signup", body, http.StatusOK).Body

	const path = "/update-login-info"
	change := map[string]string{"password": "new-secret"}
	userRequest(t, handler, http.MethodPatch, path, "", change, http.StatusUnauthorized)
	userRequest(t, handler, http.MethodPatch, path, user.Token, map[string]string{"email": "invalid"}, http.StatusUnprocessableEntity)

	data := userRequest(t, handler, http.MethodPatch, path, user.Token, change, http.StatusOK)
	var out UserOutput
	if err := json.Unmarshal(data, &out.Body); err != nil {
		t.Fatal(err)
	}
	if out.Body.ID != user.ID || out.Body.Username != name || out.Body.Email != user.Email {
		t.Fatal("password update changed user details")
	}
	userRequest(t, handler, http.MethodGet, "/refresh-token", out.Body.Token, nil, http.StatusOK)

	login := map[string]string{"username": name, "password": body["password"]}
	postUser(t, handler, "/login", login, http.StatusUnauthorized)
	login["password"] = change["password"]
	if got := postUser(t, handler, "/login", login, http.StatusOK).Body.ID; got != user.ID {
		t.Fatalf("login returned user ID %d, want %d", got, user.ID)
	}
}

func TestDatabaseErrors(t *testing.T) {
	handler, name := setupUserAPI(t)
	body := map[string]string{"username": name, "email": name + "@example.com", "password": "secret"}
	user := postUser(t, handler, "/signup", body, http.StatusOK).Body

	for _, tc := range []struct {
		method, path string
		body         any
	}{
		// PostgreSQL rejects NUL in text and a missing topic violates the foreign key.
		{http.MethodPatch, "/update-login-info", map[string]string{"username": "bad\x00name"}},
		{http.MethodPost, "/posts", map[string]any{"topic_id": -1, "content": "hello"}},
	} {
		data := userRequest(t, handler, tc.method, tc.path, user.Token, tc.body, http.StatusInternalServerError)
		var response map[string]any
		if err := json.Unmarshal(data, &response); err != nil {
			t.Fatal(err)
		}
		errors, _ := response["errors"].([]any)
		if response["detail"] != "unexpected error occurred" || len(errors) == 0 || response["token"] != nil {
			t.Errorf("%s returned unexpected error body: %s", tc.path, data)
		}
	}
}
