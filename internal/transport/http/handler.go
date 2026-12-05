package http

import (
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strings"

	"github.com/MartinAkopyan/go-users-api/internal/domain"
	"github.com/MartinAkopyan/go-users-api/internal/service"
	"github.com/go-playground/validator/v10"
)

type TokenParser interface {
	Parse(token string) (int64, domain.Role, error)
}

type Handler struct {
	svc      *service.UserService
	auth     *service.AuthService
	validate *validator.Validate
	tokens   TokenParser
	logger   *slog.Logger
}

func NewHandler(svc *service.UserService, auth *service.AuthService, tokens TokenParser, logger *slog.Logger) *Handler {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		return strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
	})
	return &Handler{svc: svc, auth: auth, validate: v, tokens: tokens, logger: logger}
}

func (h *Handler) validateRequest(w http.ResponseWriter, req any) bool {
	err := h.validate.Struct(req)

	if err != nil {
		var verrs validator.ValidationErrors
		if !errors.As(err, &verrs) {
			h.handleServiceError(w, err)
			return false
		}

		fields := make(map[string]string)

		for _, fe := range verrs {
			fields[fe.Field()] = fe.Tag()
		}

		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":  "validation failed",
			"fields": fields,
		})
		return false
	}

	return true
}
