package http

import (
	"encoding/json"
	"net/http"
	"strings"
)

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	req.Email = strings.TrimSpace(req.Email)

	if !h.validateRequest(w, req) {
		return
	}

	token, err := h.auth.Login(r.Context(), req.Email, req.Password)

	if err != nil {
		h.logger.Warn("login failed", "login", err)
		h.handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, loginResponse{Token: token})
}
