package utils

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/argon2"
)

func ValidateUsername(username string) bool {
	return len(username) >= 4
}

func ValidatePassword(password string) bool {
	return len(password) >= 4
}

func ValidateEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return false
	}
	domain := email[strings.LastIndex(email, "@")+1:]
	return strings.Contains(domain, ".") &&
		!strings.HasPrefix(domain, ".") &&
		!strings.HasSuffix(domain, ".")
}

func ValidateInfo(username, email, password *string) error {
	if username != nil && !ValidateUsername(*username) {
		return huma.Error422UnprocessableEntity("invalid username")
	}

	if email != nil && !ValidateEmail(*email) {
		return huma.Error422UnprocessableEntity("invalid email")
	}

	if password != nil && !ValidatePassword(*password) {
		return huma.Error422UnprocessableEntity("invalid password")
	}

	return nil
}

var ErrMissingJWTSecret = errors.New("JWT_SECRET_KEY is missing")

func CreateToken(id int64) (string, error) {
	key := os.Getenv("JWT_SECRET_KEY")
	if key == "" {
		return "", ErrMissingJWTSecret
	}

	now := time.Now().UTC()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(id, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
	})
	return token.SignedString([]byte(key))
}

// DecodeToken verifies the token and returns the user ID and UTC issue time.
func DecodeToken(token string) (int64, time.Time, error) {
	key := os.Getenv("JWT_SECRET_KEY")
	if key == "" {
		return 0, time.Time{}, ErrMissingJWTSecret
	}

	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) {
		return []byte(key), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil {
		return 0, time.Time{}, err
	}
	if claims.Subject == "" || claims.IssuedAt == nil {
		return 0, time.Time{}, jwt.ErrTokenRequiredClaimMissing
	}

	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return 0, time.Time{}, jwt.ErrTokenInvalidSubject
	}
	return id, claims.IssuedAt.Time.UTC(), nil
}

func HashPassword(password string) string {
	// Match Python's fixed salt and parameters for direct hash comparisons at login.
	const memory, iterations, parallelism = 32, 1, 1
	salt := []byte("forum-fixed-salt")
	hash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, 32)
	encode := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memory, iterations, parallelism, encode(salt), encode(hash))
}
