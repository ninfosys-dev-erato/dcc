package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type AutheliaClient struct {
	baseURL    string
	httpClient *http.Client
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Status string `json:"status"`
	Data   string `json:"data,omitempty"`
}

type UserInfo struct {
	Username string   `json:"username"`
	Groups   []string `json:"groups"`
	Email    string   `json:"email"`
	Name     string   `json:"name"`
}

type VerifyResponse struct {
	Status string   `json:"status"`
	User   UserInfo `json:"user"`
}

type LogoutResponse struct {
	Status string `json:"status"`
}

func NewAutheliaClient(baseURL string) *AutheliaClient {
	return &AutheliaClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Login authenticates a user using Authelia's first factor API
func (c *AutheliaClient) Login(ctx context.Context, username, password string) (*LoginResponse, error) {
	loginReq := LoginRequest{
		Username: username,
		Password: password,
	}

	jsonData, err := json.Marshal(loginReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal login request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/firstfactor", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	var loginResp LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("login failed with status %d: %s", resp.StatusCode, loginResp.Status)
	}

	return &loginResp, nil
}

// VerifySession verifies an existing session and returns user information
func (c *AutheliaClient) VerifySession(ctx context.Context, sessionCookie string) (*UserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/verify", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add session cookie
	req.Header.Set("Cookie", sessionCookie)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("verify request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("session expired or invalid")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("verify failed with status %d", resp.StatusCode)
	}

	var verifyResp VerifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&verifyResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &verifyResp.User, nil
}

// GetUserInfo gets user information for an authenticated session
func (c *AutheliaClient) GetUserInfo(ctx context.Context, sessionCookie string) (*UserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/user", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Cookie", sessionCookie)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("user info request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get user info failed with status %d", resp.StatusCode)
	}

	var userInfo UserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &userInfo, nil
}

// Logout ends the user session
func (c *AutheliaClient) Logout(ctx context.Context, sessionCookie string) error {
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/logout", nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Cookie", sessionCookie)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("logout request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("logout failed with status %d", resp.StatusCode)
	}

	return nil
}

// IsUserInGroup checks if a user belongs to a specific group
func (c *AutheliaClient) IsUserInGroup(userInfo *UserInfo, group string) bool {
	for _, g := range userInfo.Groups {
		if g == group {
			return true
		}
	}
	return false
}

// IsAdmin checks if a user is in the admin group
func (c *AutheliaClient) IsAdmin(userInfo *UserInfo) bool {
	return c.IsUserInGroup(userInfo, "admins")
}