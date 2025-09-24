package graph

import (
	"time"

	"git.ninjainfosys.com/dcc/internal/auth"
	"git.ninjainfosys.com/dcc/internal/dto"
)

// Helper function to get enhanced auth service from resolver
func (r *Resolver) getAuthService() *auth.Service {
	return r.AuthService
}

// Convert internal User to GraphQL DTO
func convertUserToGraphQL(user *auth.User) *dto.User {
	if user == nil {
		return nil
	}

	var lastLoginAt *string
	if user.LastLoginAt != nil {
		timestamp := user.LastLoginAt.Format(time.RFC3339)
		lastLoginAt = &timestamp
	}

	var userAttributes *dto.UserAttributes
	if user.Attributes != nil {
		userAttributes = &dto.UserAttributes{}
		if dept, ok := user.Attributes["department"].(string); ok {
			userAttributes.Department = &dept
		}
		if title, ok := user.Attributes["title"].(string); ok {
			userAttributes.JobTitle = &title
		}
		if phone, ok := user.Attributes["telephoneNumber"].(string); ok {
			userAttributes.PhoneNumber = &phone
		}
		if mobile, ok := user.Attributes["mobile"].(string); ok {
			userAttributes.MobileNumber = &mobile
		}
		if manager, ok := user.Attributes["manager"].(string); ok {
			userAttributes.Manager = &manager
		}
		if location, ok := user.Attributes["l"].(string); ok {
			userAttributes.Location = &location
		}
		if empID, ok := user.Attributes["employeeNumber"].(string); ok {
			userAttributes.EmployeeID = &empID
		}
	}

	permissions := make([]*dto.Permission, 0, len(user.Permissions))
	for _, perm := range user.Permissions {
		permissions = append(permissions, &dto.Permission{
			Resource: perm.Resource,
			Action:   perm.Action,
			Granted:  perm.Granted,
		})
	}

	return &dto.User{
		ID:          user.ID,
		Username:    user.Username,
		Email:       user.Email,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		DisplayName: user.DisplayName,
		Groups:      user.Groups,
		IsAdmin:     user.IsAdmin,
		IsActive:    user.IsActive,
		LastLoginAt: lastLoginAt,
		CreatedAt:   user.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   user.UpdatedAt.Format(time.RFC3339),
		Attributes:  userAttributes,
		Permissions: permissions,
	}
}

func convertSessionToGraphQL(session *auth.AuthSession, user *auth.User) *dto.AuthSession {
	if session == nil || user == nil {
		return nil
	}

	expiresAt := session.ExpiresAt.Format(time.RFC3339)

	graphSession := &dto.AuthSession{
		SessionID:   session.SessionID,
		User:        convertUserToGraphQL(user),
		ExpiresAt:   expiresAt,
		IsValid:     session.IsValid,
		LoginMethod: session.LoginMethod,
	}

	if session.IPAddress != "" {
		ip := session.IPAddress
		graphSession.IPAddress = &ip
	}
	if session.UserAgent != "" {
		agent := session.UserAgent
		graphSession.UserAgent = &agent
	}

	return graphSession
}
