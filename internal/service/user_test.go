package service

import (
	"context"
	"errors"
	"testing"

	"github.com/MartinAkopyan/go-users-api/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type fakeUserRepo struct {
	users     map[string]domain.User
	gotLimit  int
	gotOffset int
}

func (r *fakeUserRepo) Create(ctx context.Context, u domain.User) (domain.User, error) {
	if _, ok := r.users[u.Email]; ok {
		return domain.User{}, domain.ErrAlreadyExists
	}
	id := int64(len(r.users)) + 1
	u.ID = id
	r.users[u.Email] = u

	return u, nil
}

func (r *fakeUserRepo) GetByID(ctx context.Context, id int64) (domain.User, error) {
	for _, u := range r.users {
		if u.ID == id {
			return u, nil
		}
	}

	return domain.User{}, domain.ErrNotFound
}

func (r *fakeUserRepo) List(ctx context.Context, limit, offset int) ([]domain.User, error) {
	r.gotLimit = limit
	r.gotOffset = offset
	return nil, nil
}

func (r *fakeUserRepo) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	u, ok := r.users[email]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}

	return u, nil
}

func TestRegister_Success(t *testing.T) {
	repo := &fakeUserRepo{users: make(map[string]domain.User)}
	srv := NewUserService(repo)
	usr, err := srv.Register(context.Background(), "Full name", " Test@email.com  ", "password1")

	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	if usr.ID == 0 {
		t.Errorf("ID = %d, want non-zero", usr.ID)
	}

	if usr.Email != "test@email.com" {
		t.Errorf("Email = %q, want %q", usr.Email, "test@email.com")
	}

	if usr.Role != domain.RoleUser {
		t.Errorf("Role = %q, want %q", usr.Role, domain.RoleUser)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(usr.PasswordHash), []byte("password1")); err != nil {
		t.Errorf("hash doesn't match password: %v", err)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	repo := &fakeUserRepo{users: make(map[string]domain.User)}
	srv := NewUserService(repo)

	_, err := srv.Register(context.Background(), "Full name", "test@mail.com", "password1")
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	_, err = srv.Register(context.Background(), "Full Name", "test@mail.com", "password1")

	if !errors.Is(err, domain.ErrAlreadyExists) {
		t.Errorf("err = %v, want %v", err, domain.ErrAlreadyExists)
	}
}

func TestList_Pagination(t *testing.T) {
	tests := []struct {
		name       string
		limit      int
		offset     int
		wantLimit  int
		wantOffset int
	}{
		{name: "defaults", limit: 0, offset: 0, wantLimit: 20, wantOffset: 0},
		{name: "negative limit", limit: -5, offset: 0, wantLimit: 20, wantOffset: 0},
		{name: "over max", limit: 500, offset: 0, wantLimit: 100, wantOffset: 0},
		{name: "exactly max", limit: 100, offset: 0, wantLimit: 100, wantOffset: 0},
		{name: "negative offset", limit: 10, offset: -3, wantLimit: 10, wantOffset: 0},
		{name: "as is", limit: 10, offset: 40, wantLimit: 10, wantOffset: 40},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepo{users: make(map[string]domain.User)}
			srv := NewUserService(repo)

			_, err := srv.List(context.Background(), tt.limit, tt.offset)

			if err != nil {
				t.Fatalf("list failed: %v", err)
			}

			if repo.gotLimit != tt.wantLimit {
				t.Errorf("limit = %d, want %d", repo.gotLimit, tt.wantLimit)
			}

			if repo.gotOffset != tt.wantOffset {
				t.Errorf("offset = %d, want %d", repo.gotOffset, tt.wantOffset)
			}
		})
	}
}
