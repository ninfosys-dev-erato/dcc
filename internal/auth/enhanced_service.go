package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrSessionExpired     = errors.New("session expired")
	ErrUnauthorized       = errors.New("unauthorized access")
	ErrUserNotFound       = errors.New("user not found")
	ErrSessionNotFound    = errors.New("session not found")
	ErrLDAPConnection     = errors.New("LDAP connection error")
)

type EnhancedService struct {
	autheliaClient *AutheliaClient
	ldapClient     *LDAPClient
	logger         *slog.Logger
	sessionStore   *SessionStore
	config         *ServiceConfig
}

type AuthCredentials struct {
	Username   string
	Password   string
	RememberMe bool
	IPAddress  string
	UserAgent  string
}

type ServiceConfig struct {
	SessionTimeout        time.Duration
	RememberMeTimeout     time.Duration
	SessionCookieName     string
	SessionCookieDomain   string
	SessionCookieSecure   bool
	SessionCookieHTTPOnly bool
	LDAPConfig            *LDAPConfig
	AutheliaURL           string
	AdminGroups           []string
	DefaultPermissions    map[string][]Permission
}

type User struct {
	ID          string                 `json:"id"`
	Username    string                 `json:"username"`
	Email       string                 `json:"email"`
	FirstName   string                 `json:"first_name"`
	LastName    string                 `json:"last_name"`
	DisplayName string                 `json:"display_name"`
	Groups      []string               `json:"groups"`
	IsAdmin     bool                   `json:"is_admin"`
	IsActive    bool                   `json:"is_active"`
	LastLoginAt *time.Time             `json:"last_login_at,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	Attributes  map[string]interface{} `json:"attributes,omitempty"`
	Permissions []Permission           `json:"permissions"`
}

type Permission struct {
	Resource string `json:"resource"`
	Action   string `json:"action"`
	Granted  bool   `json:"granted"`
}

type AuthSession struct {
	SessionID       string    `json:"session_id"`
	UserID          string    `json:"user_id"`
	Username        string    `json:"username"`
	ExpiresAt       time.Time `json:"expires_at"`
	CreatedAt       time.Time `json:"created_at"`
	LastAccessed    time.Time `json:"last_accessed"`
	IPAddress       string    `json:"ip_address,omitempty"`
	UserAgent       string    `json:"user_agent,omitempty"`
	IsValid         bool      `json:"is_valid"`
	LoginMethod     string    `json:"login_method"`
	RememberMe      bool      `json:"remember_me"`
	AutheliaSession string    `json:"-"`
}

type SessionStore struct {
	sessions map[string]*AuthSession
	mutex    sync.RWMutex
}

type sessionMetadata struct {
	expiresAt       time.Time
	ipAddress       string
	userAgent       string
	autheliaSession string
	rememberMe      bool
}

type LoginResult struct {
	Success     bool         `json:"success"`
	User        *User        `json:"user,omitempty"`
	Session     *AuthSession `json:"session,omitempty"`
	Message     string       `json:"message"`
	RequiresMFA bool         `json:"requires_mfa"`
}

type LogoutResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func NewEnhancedService(config *ServiceConfig, logger *slog.Logger) *EnhancedService {
	if config == nil {
		panic("auth: service config cannot be nil")
	}

	// Ensure sane logger fallback for tests
	if logger == nil {
		logger = slog.Default()
	}

	// Set defaults
	if config.SessionTimeout == 0 {
		config.SessionTimeout = 24 * time.Hour
	}
	if config.RememberMeTimeout == 0 {
		config.RememberMeTimeout = 7 * 24 * time.Hour
	}
	if config.SessionCookieName == "" {
		config.SessionCookieName = "authelia_session"
	}
	if config.SessionCookieDomain == "" {
		config.SessionCookieDomain = ".dcc.local"
	}
	if config.AdminGroups == nil {
		config.AdminGroups = []string{"admins", "administrators"}
	}
	if config.DefaultPermissions == nil {
		config.DefaultPermissions = make(map[string][]Permission)
	}

	service := &EnhancedService{
		logger:       logger,
		sessionStore: NewSessionStore(),
		config:       config,
	}

	if config.AutheliaURL != "" {
		service.autheliaClient = NewAutheliaClient(config.AutheliaURL)
	}

	if config.LDAPConfig != nil {
		service.ldapClient = NewLDAPClient(config.LDAPConfig, logger)
	}

	return service
}

func NewSessionStore() *SessionStore {
	store := &SessionStore{
		sessions: make(map[string]*AuthSession),
	}

	// Start cleanup goroutine for expired sessions
	go store.cleanupExpiredSessions()

	return store
}

func (s *SessionStore) cleanupExpiredSessions() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		s.mutex.Lock()
		now := time.Now()
		for sessionID, session := range s.sessions {
			if now.After(session.ExpiresAt) {
				delete(s.sessions, sessionID)
			}
		}
		s.mutex.Unlock()
	}
}

func (s *EnhancedService) Authenticate(ctx context.Context, creds AuthCredentials) (*LoginResult, error) {
	username := strings.TrimSpace(creds.Username)
	if username == "" || creds.Password == "" {
		return &LoginResult{
			Success: false,
			Message: "Username and password are required",
		}, ErrInvalidCredentials
	}

	s.logger.Info("Authentication attempt", "username", username, "remember_me", creds.RememberMe)

	var (
		user            *User
		autheliaSession string
		requiresMFA     bool
		loginMethod     = "password"
		err             error
	)

	if s.ldapClient != nil {
		user, err = s.authenticateWithLDAP(ctx, username, creds.Password)
		if err != nil {
			s.logger.Warn("LDAP authentication failed", "error", err, "username", username)
		} else {
			loginMethod = "ldap"
		}
	}

	if user == nil && s.autheliaClient != nil {
		user, autheliaSession, requiresMFA, err = s.authenticateWithAuthelia(ctx, username, creds.Password)
		if err != nil {
			s.logger.Warn("Authelia authentication failed", "error", err, "username", username)
			return &LoginResult{
				Success: false,
				Message: "Invalid credentials",
			}, ErrInvalidCredentials
		}
		if requiresMFA && user == nil {
			// Surface MFA requirement without generic error
			return &LoginResult{
				Success:     false,
				Message:     "Additional authentication required",
				RequiresMFA: true,
			}, nil
		}
		loginMethod = "authelia"
	}

	if user == nil {
		return &LoginResult{
			Success: false,
			Message: "Authentication failed",
		}, ErrInvalidCredentials
	}

	expiry := time.Now().Add(s.config.SessionTimeout)
	if creds.RememberMe {
		expiry = time.Now().Add(s.config.RememberMeTimeout)
	}

	session, err := s.createSession(user, loginMethod, sessionMetadata{
		expiresAt:       expiry,
		ipAddress:       creds.IPAddress,
		userAgent:       creds.UserAgent,
		autheliaSession: autheliaSession,
		rememberMe:      creds.RememberMe,
	})
	if err != nil {
		s.logger.Error("Failed to create session", "error", err, "username", username)
		return &LoginResult{
			Success: false,
			Message: "Failed to create session",
		}, err
	}

	now := time.Now()
	user.LastLoginAt = &now

	s.logger.Info("Authentication successful", "username", username, "session_id", session.SessionID, "login_method", loginMethod)

	return &LoginResult{
		Success:     true,
		User:        user,
		Session:     session,
		Message:     "Authentication successful",
		RequiresMFA: requiresMFA,
	}, nil
}

func (s *EnhancedService) authenticateWithLDAP(ctx context.Context, username, password string) (*User, error) {
	ldapUser, err := s.ldapClient.AuthenticateUser(ctx, username, password)
	if err != nil {
		return nil, fmt.Errorf("LDAP authentication failed: %w", err)
	}

	// Convert LDAP user to internal user format
	user := &User{
		ID:          generateUserID(ldapUser.Username),
		Username:    ldapUser.Username,
		Email:       ldapUser.Email,
		FirstName:   ldapUser.FirstName,
		LastName:    ldapUser.LastName,
		DisplayName: ldapUser.DisplayName,
		Groups:      ldapUser.Groups,
		IsActive:    ldapUser.IsActive,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Attributes:  convertLDAPAttributes(ldapUser.Attributes),
	}

	// Check admin status
	user.IsAdmin = s.isUserAdmin(user.Groups)

	// Set permissions
	user.Permissions = s.getUserPermissions(user)

	return user, nil
}

func (s *EnhancedService) authenticateWithAuthelia(ctx context.Context, username, password string) (*User, string, bool, error) {
	if s.autheliaClient == nil {
		return nil, "", false, fmt.Errorf("Authelia client not configured")
	}

	loginResp, cookies, err := s.autheliaClient.Login(ctx, username, password)
	if err != nil {
		return nil, "", false, fmt.Errorf("Authelia authentication failed: %w", err)
	}

	status := strings.ToUpper(loginResp.Status)
	switch status {
	case "OK", "SUCCESS":
		// proceed
	case "MFA", "TOTP", "2FA", "MFA_REQUIRED":
		return nil, "", true, nil
	default:
		return nil, "", false, ErrInvalidCredentials
	}

	autheliaCookie := extractAutheliaCookie(cookies)

	var user *User
	if autheliaCookie != "" {
		if info, err := s.autheliaClient.VerifySession(ctx, autheliaCookie); err == nil && info != nil {
			user = &User{
				ID:          generateUserID(info.Username),
				Username:    info.Username,
				Email:       info.Email,
				DisplayName: info.Name,
				Groups:      info.Groups,
				IsActive:    true,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				Attributes:  make(map[string]interface{}),
			}
		}
	}

	if user == nil && s.ldapClient != nil {
		if ldapUser, err := s.getUserFromLDAP(ctx, username); err == nil {
			user = ldapUser
		}
	}

	if user == nil {
		user = &User{
			ID:          generateUserID(username),
			Username:    username,
			Email:       username + "@dcc.local",
			DisplayName: username,
			Groups:      []string{"users"},
			IsActive:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Attributes:  make(map[string]interface{}),
		}
	}

	// Derive first/last names if possible
	if user.FirstName == "" || user.LastName == "" {
		parts := strings.Fields(user.DisplayName)
		if len(parts) >= 2 {
			user.FirstName = parts[0]
			user.LastName = strings.Join(parts[1:], " ")
		}
	}
	if user.FirstName == "" {
		user.FirstName = user.Username
	}
	if user.LastName == "" {
		user.LastName = user.DisplayName
	}

	user.IsAdmin = s.isUserAdmin(user.Groups)
	user.Permissions = s.getUserPermissions(user)

	return user, autheliaCookie, false, nil
}

func (s *EnhancedService) ValidateSession(ctx context.Context, sessionID string) (*User, error) {
	session, err := s.sessionStore.GetSession(sessionID)
	if err != nil {
		return nil, ErrSessionNotFound
	}

	now := time.Now()
	if now.After(session.ExpiresAt) {
		s.sessionStore.DeleteSession(sessionID)
		return nil, ErrSessionExpired
	}

	// Update session metadata with sliding expiration
	session.LastAccessed = now
	if session.RememberMe {
		session.ExpiresAt = now.Add(s.config.RememberMeTimeout)
	} else {
		session.ExpiresAt = now.Add(s.config.SessionTimeout)
	}
	s.sessionStore.UpdateSession(session)

	// Get current user information
	user, err := s.GetUserByUsername(ctx, session.Username)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *EnhancedService) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	if s.ldapClient != nil {
		return s.getUserFromLDAP(ctx, username)
	}

	// Fallback to basic user info
	return &User{
		ID:          generateUserID(username),
		Username:    username,
		Email:       username + "@dcc.local",
		DisplayName: username,
		Groups:      []string{"users"},
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		IsAdmin:     false,
		Permissions: s.getUserPermissions(&User{Groups: []string{"users"}}),
	}, nil
}

func (s *EnhancedService) getUserFromLDAP(ctx context.Context, username string) (*User, error) {
	ldapUser, err := s.ldapClient.SearchUser(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user from LDAP: %w", err)
	}

	user := &User{
		ID:          generateUserID(ldapUser.Username),
		Username:    ldapUser.Username,
		Email:       ldapUser.Email,
		FirstName:   ldapUser.FirstName,
		LastName:    ldapUser.LastName,
		DisplayName: ldapUser.DisplayName,
		Groups:      ldapUser.Groups,
		IsActive:    ldapUser.IsActive,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Attributes:  convertLDAPAttributes(ldapUser.Attributes),
	}

	user.IsAdmin = s.isUserAdmin(user.Groups)
	user.Permissions = s.getUserPermissions(user)

	return user, nil
}

func (s *EnhancedService) GetUserByID(ctx context.Context, userID string) (*User, error) {
	// Extract username from user ID (if using our ID generation pattern)
	// This is a simplified approach - in production you'd likely have a proper user database
	username := extractUsernameFromID(userID)
	if username == "" {
		return nil, ErrUserNotFound
	}

	return s.GetUserByUsername(ctx, username)
}

func (s *EnhancedService) Logout(ctx context.Context, sessionID string) (*LogoutResult, error) {
	session, err := s.sessionStore.GetSession(sessionID)
	if err != nil {
		return &LogoutResult{
			Success: false,
			Message: "Session not found",
		}, nil // Don't return error for logout
	}

	// Try to logout from Authelia if the session was created through Authelia
	if session.LoginMethod == "authelia" && s.autheliaClient != nil && session.AutheliaSession != "" {
		if err := s.autheliaClient.Logout(ctx, session.AutheliaSession); err != nil {
			s.logger.Error("Failed to logout from Authelia", "error", err)
		}
	}

	// Remove session from store
	s.sessionStore.DeleteSession(sessionID)

	s.logger.Info("User logged out", "session_id", sessionID, "username", session.Username)

	return &LogoutResult{
		Success: true,
		Message: "Logout successful",
	}, nil
}

func (s *EnhancedService) createSession(user *User, loginMethod string, meta sessionMetadata) (*AuthSession, error) {
	sessionID := generateSessionID()
	now := time.Now()
	expiresAt := meta.expiresAt
	if expiresAt.IsZero() {
		expiresAt = now.Add(s.config.SessionTimeout)
	}

	session := &AuthSession{
		SessionID:       sessionID,
		UserID:          user.ID,
		Username:        user.Username,
		ExpiresAt:       expiresAt,
		CreatedAt:       now,
		LastAccessed:    now,
		IPAddress:       meta.ipAddress,
		UserAgent:       meta.userAgent,
		IsValid:         true,
		LoginMethod:     loginMethod,
		RememberMe:      meta.rememberMe,
		AutheliaSession: meta.autheliaSession,
	}

	s.sessionStore.SetSession(session)
	return session, nil
}

func (s *EnhancedService) isUserAdmin(groups []string) bool {
	for _, group := range groups {
		for _, adminGroup := range s.config.AdminGroups {
			if strings.EqualFold(group, adminGroup) {
				return true
			}
		}
	}
	return false
}

func (s *EnhancedService) getUserPermissions(user *User) []Permission {
	permissions := []Permission{}

	// Default user permissions
	permissions = append(permissions, Permission{
		Resource: "profile",
		Action:   "read",
		Granted:  true,
	})
	permissions = append(permissions, Permission{
		Resource: "profile",
		Action:   "update",
		Granted:  true,
	})

	// Admin permissions
	if user.IsAdmin {
		permissions = append(permissions,
			Permission{Resource: "users", Action: "read", Granted: true},
			Permission{Resource: "users", Action: "create", Granted: true},
			Permission{Resource: "users", Action: "update", Granted: true},
			Permission{Resource: "users", Action: "delete", Granted: true},
			Permission{Resource: "system", Action: "admin", Granted: true},
		)
	}

	// Group-specific permissions
	for _, group := range user.Groups {
		if groupPerms, exists := s.config.DefaultPermissions[group]; exists {
			permissions = append(permissions, groupPerms...)
		}
	}

	return permissions
}

// Session store methods
func (s *SessionStore) SetSession(session *AuthSession) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.sessions[session.SessionID] = session
}

func (s *SessionStore) GetSession(sessionID string) (*AuthSession, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	session, exists := s.sessions[sessionID]
	if !exists {
		return nil, ErrSessionNotFound
	}

	return session, nil
}

// GetSession returns a copy of the session by ID.
func (s *EnhancedService) GetSession(sessionID string) (*AuthSession, error) {
	session, err := s.sessionStore.GetSession(sessionID)
	if err != nil {
		return nil, err
	}
	copied := *session
	return &copied, nil
}

func (s *SessionStore) UpdateSession(session *AuthSession) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.sessions[session.SessionID] = session
}

func (s *SessionStore) DeleteSession(sessionID string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.sessions, sessionID)
}

// Helper functions
func generateSessionID() string {
	return uuid.New().String()
}

func generateUserID(username string) string {
	return fmt.Sprintf("user_%s", username)
}

func extractUsernameFromID(userID string) string {
	if strings.HasPrefix(userID, "user_") {
		return strings.TrimPrefix(userID, "user_")
	}
	return ""
}

func generateSecureToken() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)
}

func extractAutheliaCookie(cookies []*http.Cookie) string {
	for _, cookie := range cookies {
		if cookie == nil {
			continue
		}
		if strings.EqualFold(cookie.Name, "authelia_session") {
			return cookie.Name + "=" + cookie.Value
		}
	}
	if len(cookies) > 0 && cookies[0] != nil {
		cookie := cookies[0]
		return cookie.Name + "=" + cookie.Value
	}
	return ""
}

func convertLDAPAttributes(ldapAttrs map[string][]string) map[string]interface{} {
	attrs := make(map[string]interface{})
	for key, values := range ldapAttrs {
		if len(values) == 1 {
			attrs[key] = values[0]
		} else {
			attrs[key] = values
		}
	}
	return attrs
}

// RequireAdmin checks if user has admin privileges
func (s *EnhancedService) RequireAdmin(user *User) error {
	if !user.IsAdmin {
		return ErrUnauthorized
	}
	return nil
}

// RequireGroup checks if user belongs to specific group
func (s *EnhancedService) RequireGroup(user *User, group string) error {
	for _, g := range user.Groups {
		if strings.EqualFold(g, group) {
			return nil
		}
	}
	return ErrUnauthorized
}

// TestLDAPConnection tests the LDAP connection
func (s *EnhancedService) TestLDAPConnection(ctx context.Context) error {
	if s.ldapClient == nil {
		return fmt.Errorf("LDAP client not configured")
	}
	return s.ldapClient.TestConnection(ctx)
}

// GetAllUsers retrieves all users from LDAP
func (s *EnhancedService) GetAllUsers(ctx context.Context, filter string, limit int) ([]*User, error) {
	if s.ldapClient == nil {
		return nil, fmt.Errorf("LDAP client not configured")
	}

	ldapUsers, err := s.ldapClient.SearchUsers(ctx, filter, limit)
	if err != nil {
		return nil, err
	}

	users := make([]*User, 0, len(ldapUsers))
	for _, ldapUser := range ldapUsers {
		user := &User{
			ID:          generateUserID(ldapUser.Username),
			Username:    ldapUser.Username,
			Email:       ldapUser.Email,
			FirstName:   ldapUser.FirstName,
			LastName:    ldapUser.LastName,
			DisplayName: ldapUser.DisplayName,
			Groups:      ldapUser.Groups,
			IsActive:    ldapUser.IsActive,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Attributes:  convertLDAPAttributes(ldapUser.Attributes),
		}
		user.IsAdmin = s.isUserAdmin(user.Groups)
		user.Permissions = s.getUserPermissions(user)
		users = append(users, user)
	}

	return users, nil
}

// GetAllGroups retrieves all groups from LDAP
func (s *EnhancedService) GetAllGroups(ctx context.Context) ([]string, error) {
	if s.ldapClient == nil {
		return nil, fmt.Errorf("LDAP client not configured")
	}

	groups, err := s.ldapClient.GetAllGroups(ctx)
	if err != nil {
		return nil, err
	}

	groupNames := make([]string, 0, len(groups))
	for _, group := range groups {
		groupNames = append(groupNames, group.Name)
	}

	return groupNames, nil
}
