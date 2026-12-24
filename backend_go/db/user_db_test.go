package db

import (
	"context"
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// The helpers use the shared pool, so these tests must run serially.
func setupUserTest(t *testing.T) (alice, bob string) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgresql:///forum_test")
	if pool != nil {
		t.Fatal("expected an uninitialized database pool")
	}
	if err := InitDB(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(CloseDB)

	// Register both names before any INSERT, even if scanning its result fails.
	alice, bob = "alice_"+rand.Text(), "bob_"+rand.Text()
	t.Cleanup(func() {
		// Go cancels t.Context() before running cleanup functions.
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(ctx, "DELETE FROM users WHERE username IN ($1, $2)", alice, bob); err != nil {
			t.Errorf("clean up test users: %v", err)
		}
	})
	return alice, bob
}

func createTestUser(t *testing.T, name string) CreateUserResult {
	t.Helper()
	user, err := CreateUser(t.Context(), name, name+"@example.com", "hash1")
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func checkStoredUser(t *testing.T, id int64, name, email, hash string) {
	t.Helper()
	type storedUser struct {
		Username     string
		Email        string
		PasswordHash string
	}
	rows, err := pool.Query(t.Context(), "SELECT username, email, password_hash FROM users WHERE id = $1", id)
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[storedUser])
	if err != nil {
		t.Fatal(err)
	}
	if got.Username != name || got.Email != email || got.PasswordHash != hash {
		t.Errorf("stored (%q, %q, %q), want (%q, %q, %q)", got.Username, got.Email, got.PasswordHash, name, email, hash)
	}
}

func TestCreateUser(t *testing.T) {
	alice, bob := setupUserTest(t)
	user := createTestUser(t, alice)
	email := alice + "@example.com"
	if user.Username != alice || user.Email != email {
		t.Errorf("unexpected created user: %+v", user)
	}
	checkStoredUser(t, user.ID, alice, email, "hash1")

	if _, err := CreateUser(t.Context(), alice, bob+"@example.com", "hash2"); !errors.Is(err, ErrUserAlreadyExists) {
		t.Errorf("duplicate username: got %v, want ErrUserAlreadyExists", err)
	}
	if _, err := CreateUser(t.Context(), bob, email, "hash2"); !errors.Is(err, ErrUserAlreadyExists) {
		t.Errorf("duplicate email: got %v, want ErrUserAlreadyExists", err)
	}
}

func TestUpdateUser(t *testing.T) {
	alice, bob := setupUserTest(t)
	user := createTestUser(t, alice)
	email := bob + "@example.com"
	got, err := UpdateUser(t.Context(), user.ID, nil, &email, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != (UpdateUserResult{ID: user.ID, Username: alice, Email: email}) {
		t.Errorf("unexpected updated user: %+v", got)
	}
	checkStoredUser(t, user.ID, alice, email, "hash1")

	hash := "hash2"
	if _, err := UpdateUser(t.Context(), user.ID, &bob, nil, &hash); err != nil {
		t.Fatal(err)
	}
	checkStoredUser(t, user.ID, bob, email, hash)

	other := createTestUser(t, alice)
	if _, err := UpdateUser(t.Context(), other.ID, &bob, nil, nil); !errors.Is(err, ErrUserAlreadyExists) {
		t.Errorf("duplicate username: got %v, want ErrUserAlreadyExists", err)
	}
	if _, err := UpdateUser(t.Context(), -1, nil, nil, nil); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("missing user: got %v, want pgx.ErrNoRows", err)
	}
}

func TestFetchUserByID(t *testing.T) {
	alice, _ := setupUserTest(t)
	user := createTestUser(t, alice)
	got, err := FetchUserByID(t.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != user.ID || got.Username != alice || got.Email != user.Email || got.UpdatedAt.IsZero() {
		t.Errorf("unexpected fetched user: %+v", got)
	}
	if _, err := FetchUserByID(t.Context(), -1); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("missing user: got %v, want pgx.ErrNoRows", err)
	}
}

func TestFetchUserForLogin(t *testing.T) {
	alice, bob := setupUserTest(t)
	user := createTestUser(t, alice)
	got, err := FetchUserForLogin(t.Context(), alice, "hash1")
	if err != nil {
		t.Fatal(err)
	}
	if got != (FetchUserForLoginResult{ID: user.ID, Username: alice, Email: user.Email}) {
		t.Errorf("unexpected login user: %+v", got)
	}
	if _, err := FetchUserForLogin(t.Context(), alice, "wrong"); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("wrong password: got %v, want pgx.ErrNoRows", err)
	}
	if _, err := FetchUserForLogin(t.Context(), bob, "hash1"); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("unknown username: got %v, want pgx.ErrNoRows", err)
	}
}
