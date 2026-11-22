package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/MartinAkopyan/go-users-api/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type TokenIssuer interface {
	Issue(userID int64, role domain.Role) (string, error)
}

type AuthService struct {
	repo   UserRepository
	tokens TokenIssuer
}

func NewAuthService(repo UserRepository, tokens TokenIssuer) *AuthService {
	return &AuthService{repo: repo, tokens: tokens}
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	u, err := s.repo.GetByEmail(ctx, email)

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return "", domain.ErrInvalidCredentials
		}

		return "", fmt.Errorf("getting user by email: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))

	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return "", domain.ErrInvalidCredentials
		}

		return "", fmt.Errorf("comparing password: %w", err)
	}

	token, err := s.tokens.Issue(u.ID, u.Role)

	if err != nil {
		return "", fmt.Errorf("generating token: %w", err)
	}

	return token, nil
}
