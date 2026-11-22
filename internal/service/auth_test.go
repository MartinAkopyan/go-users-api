package service

import (
	"context"
	"errors"
	"testing"

	"github.com/MartinAkopyan/go-users-api/internal/domain"
)

type fakeIssuer struct {
	gotID   int64
	gotRole domain.Role
}

func (f *fakeIssuer) Issue(gotID int64, role domain.Role) (string, error) {
	f.gotID = gotID
	f.gotRole = role
	return "test-token", nil
}

func TestLogin_Success(t *testing.T) {
	repo := &fakeUserRepo{users: make(map[string]domain.User)}
	srv := NewUserService(repo)
	issuer := &fakeIssuer{}
	authSrv := NewAuthService(repo, issuer)

	usr, err := srv.Register(context.Background(), "Ann Jones", "ann@mail.com", "secret123")

	if err != nil {
		t.Fatalf("Failed to register user: %v", err)
	}

	token, err := authSrv.Login(context.Background(), " Ann@mail.com", "secret123")

	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}

	if token != "test-token" {
		t.Errorf("got %q, want test-token", token)
	}

	if issuer.gotID != usr.ID {
		t.Errorf("got %d, want %d", issuer.gotID, usr.ID)
	}

	if issuer.gotRole != usr.Role {
		t.Errorf("got %v, want %v", issuer.gotRole, usr.Role)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	repo := &fakeUserRepo{users: make(map[string]domain.User)}
	srv := NewUserService(repo)
	issuer := &fakeIssuer{}
	authSrv := NewAuthService(repo, issuer)

	_, err := srv.Register(context.Background(), "Ann Jones", "ann@mail.com", "secret123")
	if err != nil {
		t.Fatalf("Failed to register user: %v", err)
	}

	_, err = authSrv.Login(context.Background(), " Ann@mail.com", "wrong-password")

	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("got %v, want %v", err, domain.ErrInvalidCredentials)
	}
}

func TestLogin_UnknownEmail(t *testing.T) {
	repo := &fakeUserRepo{users: make(map[string]domain.User)}
	srv := NewUserService(repo)
	issuer := &fakeIssuer{}
	authSrv := NewAuthService(repo, issuer)

	_, err := srv.Register(context.Background(), "Ann Jones", "ann@mail.com", "secret123")
	if err != nil {
		t.Fatalf("Failed to register user: %v", err)
	}

	_, err = authSrv.Login(context.Background(), "wrong@email.com", "secret123")

	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("got %v, want %v", err, domain.ErrInvalidCredentials)
	}
}
