package graph

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/go-ldap/ldap/v3"

	"git.ninjainfosys.com/dcc/internal/auth"
	"git.ninjainfosys.com/dcc/internal/dto"
)

// Login is the resolver for the login field.
func (r *mutationResolver) Login(ctx context.Context, input dto.LoginInput) (*dto.LoginResult, error) {
	service := r.getAuthService()
	if service == nil {
		return &dto.LoginResult{
			Success: false,
			Message: "Auth service not available",
		}, nil
	}

	rememberMe := false
	if input.RememberMe != nil {
		rememberMe = *input.RememberMe
	}

	creds := auth.AuthCredentials{
		Username:   input.Username,
		Password:   input.Password,
		RememberMe: rememberMe,
		IPAddress:  auth.GetClientIPFromContext(ctx),
		UserAgent:  auth.GetUserAgentFromContext(ctx),
	}

	result, err := service.Authenticate(ctx, creds)
	if err != nil {
		message := "Authentication failed"
		if errors.Is(err, auth.ErrInvalidCredentials) {
			message = "Invalid username or password"
		}
		slog.Error("Login failed", "error", err, "username", input.Username)
		return &dto.LoginResult{
			Success: false,
			Message: message,
		}, nil
	}

	if result == nil {
		return &dto.LoginResult{
			Success: false,
			Message: "Authentication failed",
		}, nil
	}

	response := &dto.LoginResult{
		Success:     result.Success,
		Message:     result.Message,
		RequiresMfa: result.RequiresMFA,
	}

	if result.User != nil {
		response.User = convertUserToGraphQL(result.User)
	}

	if result.Session != nil && result.User != nil {
		response.Session = convertSessionToGraphQL(result.Session, result.User)
		if response.User != nil {
			response.Session.User = response.User
		}
	}

	return response, nil
}

// Logout is the resolver for the logout field.
func (r *mutationResolver) Logout(ctx context.Context) (*dto.LogoutResult, error) {
	sessionID := auth.GetSessionIDFromContext(ctx)
	if sessionID == "" {
		return &dto.LogoutResult{
			Success: true,
			Message: "No active session",
		}, nil
	}

	service := r.getAuthService()
	if service == nil {
		return &dto.LogoutResult{
			Success: false,
			Message: "Auth service not available",
		}, nil
	}

	result, err := service.Logout(ctx, sessionID)
	if err != nil {
		return &dto.LogoutResult{
			Success: false,
			Message: "Logout failed",
		}, nil
	}

	return &dto.LogoutResult{
		Success: result.Success,
		Message: result.Message,
	}, nil
}

// RefreshSession is the resolver for the refreshSession field.
func (r *mutationResolver) RefreshSession(ctx context.Context) (*dto.AuthSession, error) {
	user := auth.FromContext(ctx)
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	sessionID := auth.GetSessionIDFromContext(ctx)
	if sessionID == "" {
		return nil, fmt.Errorf("no active session")
	}

	service := r.getAuthService()
	if service == nil {
		return nil, fmt.Errorf("auth service not available")
	}

	// Validate and refresh the session
	refreshedUser, err := service.ValidateSession(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	session, err := service.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to load session: %w", err)
	}

	graphUser := convertUserToGraphQL(refreshedUser)
	graphSession := convertSessionToGraphQL(session, refreshedUser)
	if graphSession != nil {
		graphSession.User = graphUser
	}

	return graphSession, nil
}

// UpdateMyProfile is the resolver for the updateMyProfile field.
func (r *mutationResolver) UpdateMyProfile(ctx context.Context, input dto.UpdateUserInput) (*dto.User, error) {
	user := auth.FromContext(ctx)
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	// For now, return the user as-is since we're using LDAP as read-only
	// In a full implementation, you would update the user in LDAP or a user database
	slog.Info("Profile update requested", "username", user.Username, "input", input)

	return convertUserToGraphQL(user), nil
}

// ChangePassword is the resolver for the changePassword field.
func (r *mutationResolver) ChangePassword(ctx context.Context, currentPassword string, newPassword string) (bool, error) {
	user := auth.FromContext(ctx)
	if user == nil {
		return false, fmt.Errorf("authentication required")
	}

	// This would typically involve:
	// 1. Verifying the current password
	// 2. Updating the password in LDAP/Authelia
	// For now, return success
	slog.Info("Password change requested", "username", user.Username)

	return true, nil
}

// CreateUser is the resolver for the createUser field.
func (r *mutationResolver) CreateUser(ctx context.Context, input dto.CreateUserInput) (*dto.User, error) {
	return nil, fmt.Errorf("createUser not implemented")
}

// UpdateUser is the resolver for the updateUser field.
func (r *mutationResolver) UpdateUser(ctx context.Context, id string, input dto.UpdateUserInput) (*dto.User, error) {
	return nil, fmt.Errorf("updateUser not implemented")
}

// DeactivateUser is the resolver for the deactivateUser field.
func (r *mutationResolver) DeactivateUser(ctx context.Context, id string) (bool, error) {
	return false, fmt.Errorf("deactivateUser not implemented")
}

// ActivateUser is the resolver for the activateUser field.
func (r *mutationResolver) ActivateUser(ctx context.Context, id string) (bool, error) {
	return false, fmt.Errorf("activateUser not implemented")
}

// ResetUserPassword is the resolver for the resetUserPassword field.
func (r *mutationResolver) ResetUserPassword(ctx context.Context, id string, newPassword string) (bool, error) {
	return false, fmt.Errorf("resetUserPassword not implemented")
}

// AddUserToGroup is the resolver for the addUserToGroup field.
func (r *mutationResolver) AddUserToGroup(ctx context.Context, userID string, group string) (bool, error) {
	return false, fmt.Errorf("addUserToGroup not implemented")
}

// RemoveUserFromGroup is the resolver for the removeUserFromGroup field.
func (r *mutationResolver) RemoveUserFromGroup(ctx context.Context, userID string, group string) (bool, error) {
	return false, fmt.Errorf("removeUserFromGroup not implemented")
}

// Me is the resolver for the me field.
func (r *queryResolver) Me(ctx context.Context) (*dto.User, error) {
	user := auth.FromContext(ctx)
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	return convertUserToGraphQL(user), nil
}

// MySession is the resolver for the mySession field.
func (r *queryResolver) MySession(ctx context.Context) (*dto.AuthSession, error) {
	user := auth.FromContext(ctx)
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	sessionID := auth.GetSessionIDFromContext(ctx)
	if sessionID == "" {
		return nil, fmt.Errorf("no active session")
	}

	service := r.getAuthService()
	if service == nil {
		return nil, fmt.Errorf("auth service not available")
	}

	session, err := service.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to load session: %w", err)
	}

	graphUser := convertUserToGraphQL(user)
	// If context user missing details, refresh from service
	if graphUser == nil {
		if fetchedUser, fetchErr := service.GetUserByUsername(ctx, session.Username); fetchErr == nil {
			user = fetchedUser
			graphUser = convertUserToGraphQL(fetchedUser)
		}
	}

	graphSession := convertSessionToGraphQL(session, user)
	if graphSession != nil {
		graphSession.User = graphUser
	}

	return graphSession, nil
}

// ValidateSession is the resolver for the validateSession field.
func (r *queryResolver) ValidateSession(ctx context.Context) (*dto.AuthSession, error) {
	return r.MySession(ctx)
}

// Users is the resolver for the users field.
func (r *queryResolver) Users(ctx context.Context, filter *dto.UserFilter, limit *int32, offset *int32) ([]*dto.User, error) {
	user := auth.FromContext(ctx)
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	if !user.IsAdmin {
		return nil, fmt.Errorf("admin privileges required")
	}

	service := r.getAuthService()
	if service == nil {
		return nil, fmt.Errorf("auth service not available")
	}

	filters := make([]string, 0)
	if filter != nil {
		if filter.Username != nil {
			filters = append(filters, fmt.Sprintf("(uid=*%s*)", ldap.EscapeFilter(*filter.Username)))
		}
		if filter.Email != nil {
			filters = append(filters, fmt.Sprintf("(mail=*%s*)", ldap.EscapeFilter(*filter.Email)))
		}
		if filter.Department != nil {
			filters = append(filters, fmt.Sprintf("(department=*%s*)", ldap.EscapeFilter(*filter.Department)))
		}
		if filter.Search != nil {
			escaped := ldap.EscapeFilter(*filter.Search)
			filters = append(filters, fmt.Sprintf("(|(cn=*%s*)(uid=*%s*)(mail=*%s*))", escaped, escaped, escaped))
		}
		if filter.Group != nil {
			escaped := ldap.EscapeFilter(*filter.Group)
			filters = append(filters, fmt.Sprintf("(memberOf=*CN=%s,*)", escaped))
		}
	}

	ldapFilter := ""
	if len(filters) > 0 {
		ldapFilter = "(&" + strings.Join(filters, "") + ")"
	}

	limitValue := 100 // Default limit
	if limit != nil {
		limitValue = int(*limit)
		if limitValue <= 0 {
			limitValue = 100
		}
		if limitValue > 500 {
			limitValue = 500
		}
	}

	users, err := service.GetAllUsers(ctx, ldapFilter, limitValue)
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	// Apply offset if specified
	if offset != nil && *offset > 0 {
		offsetValue := int(*offset)
		if offsetValue >= len(users) {
			return []*dto.User{}, nil
		}
		users = users[offsetValue:]
	}

	graphqlUsers := make([]*dto.User, 0, len(users))
	for _, u := range users {
		graphqlUsers = append(graphqlUsers, convertUserToGraphQL(u))
	}

	return graphqlUsers, nil
}

// User is the resolver for the user field.
func (r *queryResolver) User(ctx context.Context, id string) (*dto.User, error) {
	user := auth.FromContext(ctx)
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	// Users can view their own profile, admins can view any profile
	if user.ID != id && !user.IsAdmin {
		return nil, fmt.Errorf("insufficient privileges")
	}

	service := r.getAuthService()
	if service == nil {
		return nil, fmt.Errorf("auth service not available")
	}

	targetUser, err := service.GetUserByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return convertUserToGraphQL(targetUser), nil
}

// UserByUsername is the resolver for the userByUsername field.
func (r *queryResolver) UserByUsername(ctx context.Context, username string) (*dto.User, error) {
	user := auth.FromContext(ctx)
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	// Users can view their own profile, admins can view any profile
	if user.Username != username && !user.IsAdmin {
		return nil, fmt.Errorf("insufficient privileges")
	}

	service := r.getAuthService()
	if service == nil {
		return nil, fmt.Errorf("auth service not available")
	}

	targetUser, err := service.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return convertUserToGraphQL(targetUser), nil
}

// UserPermissions is the resolver for the userPermissions field.
func (r *queryResolver) UserPermissions(ctx context.Context, userID string) ([]*dto.Permission, error) {
	user := auth.FromContext(ctx)
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	// Users can view their own permissions, admins can view any user's permissions
	if user.ID != userID && !user.IsAdmin {
		return nil, fmt.Errorf("insufficient privileges")
	}

	service := r.getAuthService()
	if service == nil {
		return nil, fmt.Errorf("auth service not available")
	}

	targetUser, err := service.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	permissions := make([]*dto.Permission, 0, len(targetUser.Permissions))
	for _, perm := range targetUser.Permissions {
		permissions = append(permissions, &dto.Permission{
			Resource: perm.Resource,
			Action:   perm.Action,
			Granted:  perm.Granted,
		})
	}

	return permissions, nil
}

// AllGroups is the resolver for the allGroups field.
func (r *queryResolver) AllGroups(ctx context.Context) ([]string, error) {
	user := auth.FromContext(ctx)
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	if !user.IsAdmin {
		return nil, fmt.Errorf("admin privileges required")
	}

	service := r.getAuthService()
	if service == nil {
		return nil, fmt.Errorf("auth service not available")
	}

	groups, err := service.GetAllGroups(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get groups: %w", err)
	}

	return groups, nil
}

// GroupMembers is the resolver for the groupMembers field.
func (r *queryResolver) GroupMembers(ctx context.Context, group string) ([]*dto.User, error) {
	user := auth.FromContext(ctx)
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	if !user.IsAdmin {
		return nil, fmt.Errorf("admin privileges required")
	}

	service := r.getAuthService()
	if service == nil {
		return nil, fmt.Errorf("auth service not available")
	}

	escapedGroup := ldap.EscapeFilter(group)
	// Get all users filtered by group membership
	filterExpr := fmt.Sprintf("(memberOf=*CN=%s,*)", escapedGroup)
	allUsers, err := service.GetAllUsers(ctx, filterExpr, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get group members: %w", err)
	}

	members := make([]*dto.User, 0)
	for _, u := range allUsers {
		for _, userGroup := range u.Groups {
			if userGroup == group {
				members = append(members, convertUserToGraphQL(u))
				break
			}
		}
	}

	return members, nil
}
