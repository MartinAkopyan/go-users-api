package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MartinAkopyan/go-users-api/internal/domain"
)

func TestLogin_Success(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{}}
	router := newTestRouter(repo)
	body := "{\"full_name\":\"Ann\", \"email\": \" Ann@mail.com \", \"password\":\"secret123\"}"
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusCreated)
	}

	loginBody := "{\"email\": \" Ann@mail.com \", \"password\":\"secret123\"}"
	reqLogin := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(loginBody))
	recLogin := httptest.NewRecorder()

	router.ServeHTTP(recLogin, reqLogin)

	var resp loginResponse

	if recLogin.Code != http.StatusOK {
		t.Fatalf("got %d, want %d", recLogin.Code, http.StatusOK)
	}

	err := json.NewDecoder(recLogin.Body).Decode(&resp)

	if err != nil {
		t.Fatalf("decode login response body: %s", err)
	}

	if strings.Count(resp.Token, ".") != 2 {
		t.Fatalf("token %q: want 3 parts separated by dots", resp.Token)

	}
}

func TestLogin_WrongPassword(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{}}
	router := newTestRouter(repo)
	body := "{\"full_name\":\"Ann\", \"email\": \" Ann@mail.com \", \"password\":\"secret123\"}"
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusCreated)
	}

	loginBody := "{\"email\": \" Ann@mail.com \", \"password\":\"wrong-pass\"}"
	reqLogin := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(loginBody))
	recLogin := httptest.NewRecorder()

	router.ServeHTTP(recLogin, reqLogin)

	if recLogin.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want %d", recLogin.Code, http.StatusUnauthorized)
	}

	if !strings.Contains(recLogin.Body.String(), "invalid credentials") {
		t.Errorf("got %q, want %q", recLogin.Body.String(), "invalid credentials")
	}
}

func TestLogin_MissingPassword(t *testing.T) {
	repo := &fakeUserRepo{users: map[int64]domain.User{}}
	router := newTestRouter(repo)
	body := "{\"email\":\"ann@mail.com\"}"
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
