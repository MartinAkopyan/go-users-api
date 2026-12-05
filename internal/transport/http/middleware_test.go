package http

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MartinAkopyan/go-users-api/internal/auth"
	"github.com/MartinAkopyan/go-users-api/internal/domain"
)

func TestRequireAuth_NoToken(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{}}
	router := newTestRouter(repo)
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("want status code %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "missing token") {
		t.Errorf("want missing token, got %s", rec.Body.String())
	}
}

func TestRequireAuth_InvalidToken(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{}}
	router := newTestRouter(repo)
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	req.Header.Set("Authorization", "Bearer not-a-token")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("want status code %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "invalid token") {
		t.Errorf("want invalid token, got %q", rec.Body.String())
	}
}

func TestRequireAuth_PutsUserInContext(t *testing.T) {
	h := NewHandler(
		nil,
		nil,
		auth.NewJWTManager(testSecret, time.Hour),
		slog.New(slog.DiscardHandler),
	)

	var got authUser
	var ok bool

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok = userFromContext(r.Context())
	})

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	req.Header.Set("Authorization", "Bearer "+testToken(t, 7, domain.RoleAdmin))
	rec := httptest.NewRecorder()

	h.requireAuth(next).ServeHTTP(rec, req)

	if !ok {
		t.Fatal("no user in context")
	}

	if got.ID != int64(7) {
		t.Errorf("want id %d, got %d", 7, got.ID)
	}

	if got.Role != domain.RoleAdmin {
		t.Errorf("want role %s, got %s", domain.RoleAdmin, got.Role)
	}

}
