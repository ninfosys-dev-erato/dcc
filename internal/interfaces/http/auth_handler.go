package http

import (
	"encoding/json"
	"net/http"

	"git.ninjainfosys.com/dcc/internal/auth"
	"git.ninjainfosys.com/dcc/internal/infrastructure/logger"
)

type AuthHandler struct {
	authService *auth.Service
	logger      *logger.Logger
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	User         *auth.User `json:"user"`
	SessionToken string     `json:"session_token,omitempty"`
	Message      string     `json:"message,omitempty"`
}

type AuthErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

func NewAuthHandler(authService *auth.Service, logger *logger.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

// Login handles user authentication
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid request body", "INVALID_REQUEST")
		return
	}

	if req.Username == "" || req.Password == "" {
		h.writeError(w, http.StatusBadRequest, "Username and password are required", "MISSING_CREDENTIALS")
		return
	}

	user, sessionToken, err := h.authService.Authenticate(r.Context(), req.Username, req.Password)
	if err != nil {
		h.logger.Error("Authentication failed", "username", req.Username, "error", err)
		
		switch err {
		case auth.ErrInvalidCredentials:
			h.writeError(w, http.StatusUnauthorized, "Invalid username or password", "INVALID_CREDENTIALS")
		default:
			h.writeError(w, http.StatusInternalServerError, "Authentication failed", "AUTH_ERROR")
		}
		return
	}

	// Set session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "authelia_session",
		Value:    sessionToken,
		Path:     "/",
		Domain:   ".dcc.local",
		MaxAge:   86400, // 24 hours
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	h.logger.Info("User authenticated successfully", "username", user.Username, "user_id", user.ID)

	response := LoginResponse{
		User:         user,
		SessionToken: sessionToken,
		Message:      "Authentication successful",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Logout handles user logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	// Get session cookie
	cookie, err := r.Cookie("authelia_session")
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "No session found", "NO_SESSION")
		return
	}

	// Logout from Authelia
	if err := h.authService.Logout(r.Context(), cookie.String()); err != nil {
		h.logger.Error("Logout failed", "error", err)
		// Continue with logout even if Authelia logout fails
	}

	// Clear session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "authelia_session",
		Value:    "",
		Path:     "/",
		Domain:   ".dcc.local",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	h.logger.Info("User logged out successfully")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Logout successful",
	})
}

// GetUser returns current user information
func (h *AuthHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	// Get session cookie
	cookie, err := r.Cookie("authelia_session")
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "No session found", "NO_SESSION")
		return
	}

	user, err := h.authService.GetUserInfo(r.Context(), cookie.String())
	if err != nil {
		h.logger.Error("Failed to get user info", "error", err)
		
		switch err {
		case auth.ErrSessionExpired:
			h.writeError(w, http.StatusUnauthorized, "Session expired", "SESSION_EXPIRED")
		case auth.ErrUserNotFound:
			h.writeError(w, http.StatusNotFound, "User not found", "USER_NOT_FOUND")
		default:
			h.writeError(w, http.StatusInternalServerError, "Failed to get user info", "USER_INFO_ERROR")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}

// ValidateSession validates the current session
func (h *AuthHandler) ValidateSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	// Get session cookie
	cookie, err := r.Cookie("authelia_session")
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "No session found", "NO_SESSION")
		return
	}

	user, err := h.authService.ValidateSession(r.Context(), cookie.String())
	if err != nil {
		h.logger.Debug("Session validation failed", "error", err)
		h.writeError(w, http.StatusUnauthorized, "Invalid session", "INVALID_SESSION")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"valid": true,
		"user":  user,
	})
}

// RequireAuth middleware to protect routes
func (h *AuthHandler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("authelia_session")
		if err != nil {
			h.writeError(w, http.StatusUnauthorized, "Authentication required", "AUTH_REQUIRED")
			return
		}

		user, err := h.authService.ValidateSession(r.Context(), cookie.String())
		if err != nil {
			h.writeError(w, http.StatusUnauthorized, "Invalid session", "INVALID_SESSION")
			return
		}

		// Add user to request context for downstream handlers
		ctx := r.Context()
		ctx = auth.WithUser(ctx, user)
		r = r.WithContext(ctx)

		next(w, r)
	}
}

// RequireAdmin middleware to protect admin routes
func (h *AuthHandler) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return h.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		user := auth.FromContext(r.Context())
		if user == nil {
			h.writeError(w, http.StatusInternalServerError, "User context not found", "CONTEXT_ERROR")
			return
		}

		if err := h.authService.RequireAdmin(user); err != nil {
			h.writeError(w, http.StatusForbidden, "Admin privileges required", "ADMIN_REQUIRED")
			return
		}

		next(w, r)
	})
}

// Helper method to write error responses
func (h *AuthHandler) writeError(w http.ResponseWriter, statusCode int, message, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	errorResp := AuthErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
		Code:    code,
	}
	
	json.NewEncoder(w).Encode(errorResp)
}