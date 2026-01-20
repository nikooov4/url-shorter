package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"url-shorter/internal/repository"
)

type UsersHandler struct {
	repo repository.UserRepository
}

type createUserRequest struct {
	Username string `json:"username"`
}

func NewUsersHandler(repo repository.UserRepository) *UsersHandler {
	return &UsersHandler{repo: repo}
}

func (h *UsersHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	var req createUserRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "BAD_JSON", "invalid json")
		return
	}

	// Если получилось декодировать что-то ещё — значит в body был второй JSON
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeAPIError(w, http.StatusBadRequest, "BAD_JSON", "invalid json")
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" {
		writeAPIError(w, http.StatusBadRequest, "VALIDATION_ERROR", "username is required")
		return
	}
	u, err := h.repo.Create(r.Context(), req.Username)
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			writeAPIError(w, http.StatusConflict, "USER_EXISTS", "user already exists")
			return
		}
		log.Printf("create user: %v", err)
		writeAPIError(w, http.StatusInternalServerError, "INTERNAL", "internal error")
		return

	}

	writeJSON(w, http.StatusCreated, u)

}
