package http

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MartinAkopyan/go-users-api/internal/auth"
	"github.com/MartinAkopyan/go-users-api/internal/domain"
	"github.com/MartinAkopyan/go-users-api/internal/service"
)

const testSecret = "test-secret"

type fakeUserRepo struct {
	users map[int64]domain.User
}

func (f *fakeUserRepo) Create(ctx context.Context, user domain.User) (domain.User, error) {
	for _, fu := range f.users {
		if fu.Email == user.Email {
			return domain.User{}, domain.ErrAlreadyExists
		}
	}

	user.ID = int64(len(f.users)) + 1
	f.users[user.ID] = user
	return user, nil
}

func (f *fakeUserRepo) GetByID(ctx context.Context, id int64) (domain.User, error) {
	if user, ok := f.users[id]; ok {
		return user, nil
	}

	return domain.User{}, domain.ErrNotFound
}

func (f *fakeUserRepo) List(ctx context.Context, limit, offset int) ([]domain.User, error) {
	var users []domain.User

	for _, u := range f.users {
		users = append(users, u)
	}

	return users, nil
}

func (f *fakeUserRepo) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	for _, u := range f.users {
		if u.Email == email {
			return u, nil
		}
	}

	return domain.User{}, domain.ErrNotFound
}

func newTestRouter(repo *fakeUserRepo) http.Handler {
	svc := service.NewUserService(repo)
	jwtManager := auth.NewJWTManager(testSecret, time.Hour)
	authSvc := service.NewAuthService(repo, jwtManager)
	h := NewHandler(svc, authSvc, jwtManager, slog.New(slog.DiscardHandler))
	return NewRouter(h)
}

func testToken(t *testing.T, id int64, role domain.Role) string {
	t.Helper()
	token, err := auth.NewJWTManager(testSecret, time.Hour).Issue(id, role)

	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	return token
}

func TestGetUser_Success(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{
		1: {ID: 1, Email: "ann@mail.com", PasswordHash: "secret-hash", Role: domain.RoleUser}},
	}

	router := newTestRouter(repo)
	var resp userResponse
	req := httptest.NewRequest(http.MethodGet, "/users/1", nil)
	req.Header.Set("Authorization", "Bearer "+testToken(t, 1, domain.RoleUser))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusOK)
	}

	if strings.Contains(rec.Body.String(), "secret-hash") {
		t.Errorf("response contains password hash: %s", rec.Body.String())
	}

	err := json.NewDecoder(rec.Body).Decode(&resp)

	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp.Email != "ann@mail.com" {
		t.Errorf("got %s, want %s", resp.Email, "ann@mail.com")
	}
}

func TestGetUser_NotFound(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{}}
	router := newTestRouter(repo)
	req := httptest.NewRequest(http.MethodGet, "/users/999", nil)
	req.Header.Set("Authorization", "Bearer "+testToken(t, 1, domain.RoleUser))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestGetUser_InvalidID(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{}}
	router := newTestRouter(repo)
	req := httptest.NewRequest(http.MethodGet, "/users/abc", nil)
	req.Header.Set("Authorization", "Bearer "+testToken(t, 1, domain.RoleUser))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestCreateUser_Success(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{}}
	router := newTestRouter(repo)
	body := "{\"full_name\":\"Ann\", \"email\": \" Ann@mail.com \", \"password\":\"secret123\"}"
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	rec := httptest.NewRecorder()
	var resp userResponse

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusCreated)
	}

	if strings.Contains(rec.Body.String(), "password") {
		t.Errorf("response contains password hash: %s", rec.Body.String())
	}

	err := json.NewDecoder(rec.Body).Decode(&resp)

	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp.Email != "ann@mail.com" {
		t.Errorf("got %s, want %s", resp.Email, "ann@mail.com")
	}
}

func TestCreateUser_Duplicate(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{
		1: {ID: 1, FullName: "Ann", Email: "ann@mail.com", PasswordHash: "secret123"},
	}}
	router := newTestRouter(repo)
	body := "{\"full_name\":\"Ann\", \"email\": \" Ann@mail.com \", \"password\":\"secret123\"}"
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusConflict)
	}
}

func TestCreateUser_ValidationFailed(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{}}
	router := newTestRouter(repo)
	body := "{\"full_name\":\"\", \"email\": \" Annmail.com \", \"password\":\"123\"}"
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	rec := httptest.NewRecorder()

	var resp struct {
		Fields map[string]string `json:"fields"`
	}

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusBadRequest)
	}

	err := json.NewDecoder(rec.Body).Decode(&resp)

	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	for _, name := range []string{"full_name", "email", "password"} {
		if _, ok := resp.Fields[name]; !ok {
			t.Errorf("fields has no %q: %v", name, resp.Fields)
		}
	}
}

func TestCreateUser_InvalidJSON(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{}}
	router := newTestRouter(repo)
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader("ffa"))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestListUsers_Success(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{
		1: {ID: 1, FullName: "Ann", Email: "ann@mail.com", PasswordHash: "secret-hash", Role: domain.RoleUser},
		2: {ID: 2, FullName: "Bob", Email: "bob@mail.com", PasswordHash: "secret-hash", Role: domain.RoleUser},
	}}
	router := newTestRouter(repo)
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	req.Header.Set("Authorization", "Bearer "+testToken(t, 1, domain.RoleUser))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	var users []userResponse

	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusOK)
	}

	if strings.Contains(rec.Body.String(), "secret-hash") {
		t.Errorf("response contains password hash: %s", rec.Body.String())
	}

	err := json.NewDecoder(rec.Body).Decode(&users)

	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(users) != 2 {
		t.Errorf("got %d, want %d", len(users), 2)
	}
}

func TestListUsers_Empty(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{}}
	router := newTestRouter(repo)
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	req.Header.Set("Authorization", "Bearer "+testToken(t, 1, domain.RoleUser))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusOK)
	}

	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("got %s, want %s", rec.Body.String(), "[]")
	}
}

func TestListUsers_InvalidLimit(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{}}
	router := newTestRouter(repo)
	req := httptest.NewRequest(http.MethodGet, "/users?limit=abc", nil)
	req.Header.Set("Authorization", "Bearer "+testToken(t, 1, domain.RoleUser))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
