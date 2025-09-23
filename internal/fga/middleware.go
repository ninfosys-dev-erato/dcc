package fga

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// UserContextKey is the key used to store user information in context
type UserContextKey string

const (
	UserIDKey UserContextKey = "user_id"
	FGAKey    UserContextKey = "fga_client"
)

// AuthMiddleware extracts user information and adds FGA client to context
func AuthMiddleware(fgaClient *Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract user ID from headers (adjust based on your auth system)
			userID := r.Header.Get("X-User-ID")
			if userID == "" {
				// Try to extract from Authorization header or other sources
				auth := r.Header.Get("Authorization")
				if auth != "" {
					// Parse JWT token or other auth mechanism
					userID = extractUserFromAuth(auth)
				}
			}

			// Add user ID and FGA client to context
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			ctx = context.WithValue(ctx, FGAKey, fgaClient)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// extractUserFromAuth extracts user ID from authorization header
// This is a placeholder - implement based on your auth system
func extractUserFromAuth(auth string) string {
	// Example: Bearer token
	if strings.HasPrefix(auth, "Bearer ") {
		// Parse JWT token and extract user ID
		// For now, return a mock user ID
		return "user123"
	}
	return ""
}

// RequirePermission creates a middleware that checks FGA permissions
func RequirePermission(relation, objectType string, objectIDExtractor func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := GetUserID(r.Context())
			if userID == "" {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			fgaClient := GetFGAClient(r.Context())
			if fgaClient == nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			objectID := objectIDExtractor(r)
			if objectID == "" {
				http.Error(w, "Bad request", http.StatusBadRequest)
				return
			}

			object := fmt.Sprintf("%s:%s", objectType, objectID)
			allowed, err := fgaClient.Check(r.Context(), fmt.Sprintf("user:%s", userID), relation, object)
			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			if !allowed {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// Helper functions to extract from context

func GetUserID(ctx context.Context) string {
	if userID, ok := ctx.Value(UserIDKey).(string); ok {
		return userID
	}
	return ""
}

func GetFGAClient(ctx context.Context) *Client {
	if client, ok := ctx.Value(FGAKey).(*Client); ok {
		return client
	}
	return nil
}

// GraphQL specific middleware for field-level authorization
type GraphQLAuthExtension struct {
	fgaClient *Client
}

func NewGraphQLAuthExtension(fgaClient *Client) *GraphQLAuthExtension {
	return &GraphQLAuthExtension{
		fgaClient: fgaClient,
	}
}

// CheckFieldPermission checks if user can access a specific field
func (e *GraphQLAuthExtension) CheckFieldPermission(ctx context.Context, userID, relation, object string) bool {
	allowed, err := e.fgaClient.Check(ctx, fmt.Sprintf("user:%s", userID), relation, object)
	if err != nil {
		// Log error and deny access by default
		return false
	}
	return allowed
}