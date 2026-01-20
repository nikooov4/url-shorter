package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"url-shorter/internal/repository"
	"url-shorter/internal/service"
)

type URLsHandler struct {
	svc     *service.URLService
	baseURL string
}

type shortenRequest struct {
	UserID int64  `json:"user_id"`
	URL    string `json:"url"`
}

type shortenResponse struct {
	ShortKey string `json:"short_key"`
	ShortURL string `json:"short_url"`
}

func NewURLHandler(svc *service.URLService, baseURL string) *URLsHandler {
	return &URLsHandler{svc: svc, baseURL: baseURL}
}

func (h *URLsHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}

	var req shortenRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "BAD_JSON", "invalid JSON")
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeAPIError(w, http.StatusBadRequest, "BAD_JSON", "invalid JSON")
		return
	}

	req.URL = strings.TrimSpace(req.URL)
	if req.UserID <= 0 {
		writeAPIError(w, http.StatusBadRequest, "VALIDATION_ERROR", "user_id must be a positive integer")
		return
	}
	if req.URL == "" {
		writeAPIError(w, http.StatusBadRequest, "VALIDATION_ERROR", "url is required")
		return
	}
	if !(strings.HasPrefix(req.URL, "http://") || strings.HasPrefix(req.URL, "https://")) {
		writeAPIError(w, http.StatusBadRequest, "VALIDATION_ERROR", "url must start with http:// or https://")
		return
	}

	u, err := h.svc.Shorten(r.Context(), req.UserID, req.URL)
	if err != nil {
		if err == repository.ErrNotFound {
			writeAPIError(w, http.StatusNotFound, "USER_NOT_FOUND", "user not found")
			return
		}
		writeAPIError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	shortURL := strings.TrimRight(h.baseURL, "/") + "/" + u.ShortKey
	resp := shortenResponse{
		ShortKey: u.ShortKey,
		ShortURL: shortURL,
	}

	writeJSON(w, http.StatusCreated, resp)
}

func (h *URLsHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeAPIError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}

	key := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/"))
	if key == "" {
		writeAPIError(w, http.StatusBadRequest, "VALIDATION_ERROR", "short key is required")
		return
	}

	u, err := h.svc.Resolve(r.Context(), key)
	if err != nil {
		if err == repository.ErrNotFound {
			writeAPIError(w, http.StatusNotFound, "NOT_FOUND", "not found")
			return
		}
		writeAPIError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	http.Redirect(w, r, u.OriginalURL, http.StatusFound)
}
