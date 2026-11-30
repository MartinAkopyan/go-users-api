package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/MartinAkopyan/go-users-api/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

func TestParse_RoundTrip(t *testing.T) {
	m := NewJWTManager("test-secret", time.Hour)
	token, err := m.Issue(7, domain.RoleAdmin)

	if err != nil {
		t.Fatalf("failed to issue token: %v", err)
	}

	id, role, err := m.Parse(token)

	if err != nil {
		t.Fatalf("failed to parse token: %v", err)
	}

	if id != 7 {
		t.Errorf("id: got %d, want %d", id, 7)
	}

	if role != domain.RoleAdmin {
		t.Errorf("role: got %q, want %q", role, domain.RoleAdmin)
	}
}

func TestParse_WrongSecret(t *testing.T) {
	m := NewJWTManager("test-a", time.Hour)
	m2 := NewJWTManager("test-b", time.Hour)

	token, err := m.Issue(7, domain.RoleAdmin)

	if err != nil {
		t.Fatalf("failed to issue token: %v", err)
	}

	_, _, err = m2.Parse(token)

	if err == nil {
		t.Fatalf("token signed with another secret: expected error, got nil")
	}
}

func TestParse_ExpiredToken(t *testing.T) {
	m := NewJWTManager("test-secret", -time.Minute)
	token, err := m.Issue(7, domain.RoleAdmin)

	if err != nil {
		t.Fatalf("failed to issue token: %v", err)
	}

	_, _, err = m.Parse(token)

	if err == nil {
		t.Fatalf("token expired: expected error, got nil")
	}

	if !errors.Is(err, jwt.ErrTokenExpired) {
		t.Fatalf("token expired: got %v, want %v", err, jwt.ErrTokenExpired)
	}
}
