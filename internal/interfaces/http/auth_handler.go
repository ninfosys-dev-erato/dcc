package http

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"git.ninjainfosys.com/dcc/internal/auth"
	"git.ninjainfosys.com/dcc/internal/config"
	"git.ninjainfosys.com/dcc/internal/infrastructure/logger"
)

type AuthHandler struct {
	authService *auth.Service
	logger      *logger.Logger
	sessionCfg  config.SessionConfig
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Remember bool   `json:"remember_me,omitempty"`
}

type LoginResponse struct {
	User         APIUser `json:"user"`
	SessionToken string  `json:"session_token,omitempty"`
	Message      string  `json:"message,omitempty"`
}

type APIUser struct {
	ID       string   `json:"id"`
	Username string   `json:"username"`
	Email    string   `json:"email"`
	Name     string   `json:"name"`
	Groups   []string `json:"groups"`
	IsAdmin  bool     `json:"is_admin"`
	LoginAt  string   `json:"login_at"`
}

type AuthErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

func NewAuthHandler(authService *auth.Service, logger *logger.Logger, sessionCfg config.SessionConfig) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
		sessionCfg:  sessionCfg,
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

	if strings.TrimSpace(req.Username) == "" || req.Password == "" {
		h.writeError(w, http.StatusBadRequest, "Username and password are required", "MISSING_CREDENTIALS")
		return
	}

	credentials := auth.AuthCredentials{
		Username:   strings.TrimSpace(req.Username),
		Password:   req.Password,
		RememberMe: req.Remember,
		IPAddress:  extractClientIP(r),
		UserAgent:  r.UserAgent(),
	}

	result, err := h.authService.Authenticate(r.Context(), credentials)
	if err != nil {
		h.logger.Error("Authentication failed", "username", req.Username, "error", err)
		if errors.Is(err, auth.ErrInvalidCredentials) {
			h.writeError(w, http.StatusUnauthorized, "Invalid username or password", "INVALID_CREDENTIALS")
			return
		}
		h.writeError(w, http.StatusInternalServerError, "Authentication failed", "AUTH_ERROR")
		return
	}

	if result == nil {
		h.writeError(w, http.StatusInternalServerError, "Authentication service error", "AUTH_ERROR")
		return
	}

	if !result.Success {
		status := http.StatusUnauthorized
		code := "AUTH_ERROR"
		message := result.Message
		if result.RequiresMFA {
			status = http.StatusForbidden
			code = "MFA_REQUIRED"
			if message == "" {
				message = "Additional authentication required"
			}
		}
		h.writeError(w, status, message, code)
		return
	}

	if result.Session == nil || result.User == nil {
		h.writeError(w, http.StatusInternalServerError, "Session data missing", "AUTH_ERROR")
		return
	}

	h.setSessionCookie(w, result.Session)
	h.logger.Info("User authenticated successfully", "username", result.User.Username, "user_id", result.User.ID)

	response := LoginResponse{
		User:         mapAPIUser(result.User),
		SessionToken: result.Session.SessionID,
		Message:      result.Message,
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
	cookie, err := r.Cookie(h.sessionCfg.CookieName)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "No session found", "NO_SESSION")
		return
	}

	// Logout via auth service
	if _, err := h.authService.Logout(r.Context(), cookie.Value); err != nil {
		h.logger.Error("Logout failed", "error", err)
		// Continue with logout even if Authelia logout fails
	}

	// Clear session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     h.sessionCfg.CookieName,
		Value:    "",
		Path:     "/",
		Domain:   h.sessionCfg.Domain,
		MaxAge:   -1,
		HttpOnly: h.sessionCfg.HTTPOnly,
		Secure:   h.sessionCfg.Secure,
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
	cookie, err := r.Cookie(h.sessionCfg.CookieName)
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "No session found", "NO_SESSION")
		return
	}

	ctx := auth.WithClientMetadata(r.Context(), extractClientIP(r), r.UserAgent())
	user, err := h.authService.ValidateSession(ctx, cookie.Value)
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

	apiUser := mapAPIUser(user)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(apiUser)
}

// ValidateSession validates the current session
func (h *AuthHandler) ValidateSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED")
		return
	}

	// Get session cookie
	cookie, err := r.Cookie(h.sessionCfg.CookieName)
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "No session found", "NO_SESSION")
		return
	}

	ctx := auth.WithClientMetadata(r.Context(), extractClientIP(r), r.UserAgent())
	user, err := h.authService.ValidateSession(ctx, cookie.Value)
	if err != nil {
		h.logger.Debug("Session validation failed", "error", err)
		h.writeError(w, http.StatusUnauthorized, "Invalid session", "INVALID_SESSION")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"valid": true,
		"user":  mapAPIUser(user),
	})
}

// RequireAuth middleware to protect routes
func (h *AuthHandler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(h.sessionCfg.CookieName)
		if err != nil {
			h.writeError(w, http.StatusUnauthorized, "Authentication required", "AUTH_REQUIRED")
			return
		}

		ctx := auth.WithClientMetadata(r.Context(), extractClientIP(r), r.UserAgent())
		user, err := h.authService.ValidateSession(ctx, cookie.Value)
		if err != nil {
			h.writeError(w, http.StatusUnauthorized, "Invalid session", "INVALID_SESSION")
			return
		}

		// Add user to request context for downstream handlers
		ctx = auth.WithUser(ctx, user)
		ctx = auth.WithSessionID(ctx, cookie.Value)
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

func (h *AuthHandler) setSessionCookie(w http.ResponseWriter, session *auth.AuthSession) {
	if session == nil {
		return
	}

	expiresAt := session.ExpiresAt.UTC()
	maxAge := int(time.Until(expiresAt).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}

	cookie := &http.Cookie{
		Name:     h.sessionCfg.CookieName,
		Value:    session.SessionID,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   maxAge,
		Secure:   h.sessionCfg.Secure,
		HttpOnly: h.sessionCfg.HTTPOnly,
		SameSite: http.SameSiteLaxMode,
	}

	if h.sessionCfg.Domain != "" {
		cookie.Domain = h.sessionCfg.Domain
	}

	http.SetCookie(w, cookie)
}

func mapAPIUser(user *auth.User) APIUser {
	if user == nil {
		return APIUser{}
	}

	name := strings.TrimSpace(user.DisplayName)
	if name == "" {
		fullName := strings.TrimSpace(user.FirstName + " " + user.LastName)
		if fullName != "" {
			name = fullName
		} else {
			name = user.Username
		}
	}

	loginAt := time.Now().UTC().Format(time.RFC3339)
	if user.LastLoginAt != nil {
		loginAt = user.LastLoginAt.UTC().Format(time.RFC3339)
	}

	return APIUser{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Name:     name,
		Groups:   user.Groups,
		IsAdmin:  user.IsAdmin,
		LoginAt:  loginAt,
	}
}

func extractClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}

	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return strings.TrimSpace(realIP)
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}

	return r.RemoteAddr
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
