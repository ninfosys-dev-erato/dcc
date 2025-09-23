package auth

import (
	"context"
	"errors"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrSessionExpired     = errors.New("session expired")
	ErrUnauthorized      = errors.New("unauthorized access")
	ErrUserNotFound      = errors.New("user not found")
)

type Service struct {
	autheliaClient *AutheliaClient
}

type User struct {
	ID       string    `json:"id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	Name     string    `json:"name"`
	Groups   []string  `json:"groups"`
	IsAdmin  bool      `json:"is_admin"`
	LoginAt  time.Time `json:"login_at"`
}

type AuthSession struct {
	User        *User     `json:"user"`
	SessionID   string    `json:"session_id"`
	ExpiresAt   time.Time `json:"expires_at"`
	SessionData string    `json:"session_data"`
}

func NewService(autheliaBaseURL string) *Service {
	return &Service{
		autheliaClient: NewAutheliaClient(autheliaBaseURL),
	}
}

// Authenticate validates user credentials and returns session information
func (s *Service) Authenticate(ctx context.Context, username, password string) (*User, string, error) {
	// Authenticate with Authelia
	loginResp, err := s.autheliaClient.Login(ctx, username, password)
	if err != nil {
		return nil, "", ErrInvalidCredentials
	}

	if loginResp.Status != "OK" {
		return nil, "", ErrInvalidCredentials
	}

	// For now, we'll create a simple session token
	// In production, you might want to use JWT or a more secure session mechanism
	sessionToken := generateSessionToken()

	// Get user info
	userInfo, err := s.getUserInfoByUsername(username)
	if err != nil {
		return nil, "", err
	}

	return userInfo, sessionToken, nil
}

// ValidateSession validates a session token and returns user information
func (s *Service) ValidateSession(ctx context.Context, sessionCookie string) (*User, error) {
	userInfo, err := s.autheliaClient.VerifySession(ctx, sessionCookie)
	if err != nil {
		return nil, ErrSessionExpired
	}

	user := &User{
		ID:       userInfo.Username, // Using username as ID for simplicity
		Username: userInfo.Username,
		Email:    userInfo.Email,
		Name:     userInfo.Name,
		Groups:   userInfo.Groups,
		IsAdmin:  s.autheliaClient.IsAdmin(userInfo),
		LoginAt:  time.Now(),
	}

	return user, nil
}

// GetUserInfo retrieves user information for an authenticated session
func (s *Service) GetUserInfo(ctx context.Context, sessionCookie string) (*User, error) {
	userInfo, err := s.autheliaClient.GetUserInfo(ctx, sessionCookie)
	if err != nil {
		return nil, ErrUserNotFound
	}

	user := &User{
		ID:       userInfo.Username,
		Username: userInfo.Username,
		Email:    userInfo.Email,
		Name:     userInfo.Name,
		Groups:   userInfo.Groups,
		IsAdmin:  s.autheliaClient.IsAdmin(userInfo),
		LoginAt:  time.Now(),
	}

	return user, nil
}

// Logout ends a user session
func (s *Service) Logout(ctx context.Context, sessionCookie string) error {
	return s.autheliaClient.Logout(ctx, sessionCookie)
}

// RequireAdmin checks if a user has admin privileges
func (s *Service) RequireAdmin(user *User) error {
	if !user.IsAdmin {
		return ErrUnauthorized
	}
	return nil
}

// RequireGroup checks if a user belongs to a specific group
func (s *Service) RequireGroup(user *User, group string) error {
	for _, g := range user.Groups {
		if g == group {
			return nil
		}
	}
	return ErrUnauthorized
}

// Helper function to get user info by username (mock implementation)
func (s *Service) getUserInfoByUsername(username string) (*User, error) {
	// This is a simplified implementation
	// In a real scenario, you might fetch this from Authelia or a user database
	return &User{
		ID:       username,
		Username: username,
		Email:    username + "@dcc.local",
		Name:     username,
		Groups:   []string{"admins"}, // This should come from Authelia
		IsAdmin:  true,                // This should be determined by group membership
		LoginAt:  time.Now(),
	}, nil
}

// generateSessionToken creates a simple session token
// In production, use a more secure method like JWT
func generateSessionToken() string {
	return "session_" + time.Now().Format("20060102150405")
}