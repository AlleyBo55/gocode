package apiserver

import (
	"encoding/json"
	"net/http"

	"github.com/AlleyBo55/gocode/internal/httputil"
)

// Config holds the API server configuration.
type Config struct {
	Version string
}

// ChatRequest is the request body for POST /v1/chat.
type ChatRequest struct {
	Message string `json:"message"`
}

// ChatResponse is the response body for POST /v1/chat.
type ChatResponse struct {
	Response string `json:"response"`
	Error    string `json:"error,omitempty"`
}

// StatusResponse is the response body for GET /v1/status.
type StatusResponse struct {
	Messages int    `json:"messages"`
	Model    string `json:"model"`
}

// NewHandler creates an http.Handler with all API routes.
// The chatFn callback processes a user message and returns the assistant response text.
// The statusFn callback returns (messageCount, modelName).
// authValidator is optional — if non-nil, it checks Bearer tokens on non-health endpoints.
func NewHandler(cfg Config, chatFn func(msg string) (string, error), statusFn func() (int, string), authValidator ...func(string) bool) http.Handler {
	mux := http.NewServeMux()

	// Auth middleware: wraps handlers that need authentication.
	requireAuth := func(next http.HandlerFunc) http.HandlerFunc {
		if len(authValidator) == 0 || authValidator[0] == nil {
			return next
		}
		validate := authValidator[0]
		return func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth == "" || len(auth) < 8 || auth[:7] != "Bearer " {
				httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			if !validate(auth[7:]) {
				httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			next(w, r)
		}
	}

	mux.HandleFunc("/v1/health", func(w http.ResponseWriter, r *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": cfg.Version})
	})

	mux.HandleFunc("/v1/chat", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		if req.Message == "" {
			httputil.WriteError(w, http.StatusBadRequest, "message is required")
			return
		}
		resp, err := chatFn(req.Message)
		if err != nil {
			httputil.WriteJSON(w, http.StatusInternalServerError, ChatResponse{Error: err.Error()})
			return
		}
		httputil.WriteJSON(w, http.StatusOK, ChatResponse{Response: resp})
	}))

	mux.HandleFunc("/v1/status", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		msgs, model := statusFn()
		httputil.WriteJSON(w, http.StatusOK, StatusResponse{Messages: msgs, Model: model})
	}))

	return mux
}
