package auth

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"
)

type LDAPConfig struct {
	URL               string
	BaseDN            string
	UserSearchBase    string
	GroupSearchBase   string
	BindDN            string
	BindPassword      string
	UserFilter        string
	GroupFilter       string
	UserAttributes    []string
	GroupAttributes   []string
	TLSConfig         *tls.Config
	ConnectionTimeout time.Duration
	RequestTimeout    time.Duration
}

type LDAPClient struct {
	config *LDAPConfig
	logger *slog.Logger
}

type LDAPUser struct {
	DN          string
	Username    string
	Email       string
	FirstName   string
	LastName    string
	DisplayName string
	Groups      []string
	Attributes  map[string][]string
	IsActive    bool
}

type LDAPGroup struct {
	DN          string
	Name        string
	Description string
	Members     []string
}

func NewLDAPClient(config *LDAPConfig, logger *slog.Logger) *LDAPClient {
	if logger == nil {
		logger = slog.Default()
	}
	if config.UserFilter == "" {
		config.UserFilter = "(&(objectClass=person)(uid=%s))"
	}
	if config.GroupFilter == "" {
		config.GroupFilter = "(&(objectClass=groupOfUniqueNames)(member=%s))"
	}
	if config.UserAttributes == nil {
		config.UserAttributes = []string{
			"uid", "cn", "sn", "givenName", "mail", "displayName",
			"telephoneNumber", "mobile", "title", "department",
			"manager", "employeeNumber", "l", "description",
			"memberOf",
		}
	}
	if config.GroupAttributes == nil {
		config.GroupAttributes = []string{"cn", "description", "uniqueMember"}
	}
	if config.ConnectionTimeout == 0 {
		config.ConnectionTimeout = 30 * time.Second
	}
	if config.RequestTimeout == 0 {
		config.RequestTimeout = 30 * time.Second
	}

	return &LDAPClient{
		config: config,
		logger: logger,
	}
}

func (c *LDAPClient) connect(ctx context.Context) (*ldap.Conn, error) {
	conn, err := ldap.DialURL(c.config.URL, ldap.DialWithTLSConfig(c.config.TLSConfig))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to LDAP server: %w", err)
	}

	// Set connection timeout
	conn.SetTimeout(c.config.ConnectionTimeout)

	// Bind with service account
	if c.config.BindDN != "" {
		err = conn.Bind(c.config.BindDN, c.config.BindPassword)
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("failed to bind to LDAP server: %w", err)
		}
	}

	return conn, nil
}

func (c *LDAPClient) SearchUser(ctx context.Context, username string) (*LDAPUser, error) {
	conn, err := c.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	searchBase := c.config.UserSearchBase
	if searchBase == "" {
		searchBase = c.config.BaseDN
	}

	searchFilter := fmt.Sprintf(c.config.UserFilter, ldap.EscapeFilter(username))

	searchRequest := ldap.NewSearchRequest(
		searchBase,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		0, // Size limit
		int(c.config.RequestTimeout.Seconds()),
		false,
		searchFilter,
		c.config.UserAttributes,
		nil,
	)

	sr, err := conn.Search(searchRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to search for user: %w", err)
	}

	if len(sr.Entries) == 0 {
		return nil, fmt.Errorf("user not found: %s", username)
	}

	if len(sr.Entries) > 1 {
		c.logger.Warn("Multiple users found for username", "username", username, "count", len(sr.Entries))
	}

	entry := sr.Entries[0]
	user := c.entryToUser(entry)

	// Get user groups
	groups, err := c.getUserGroups(ctx, user.DN)
	if err != nil {
		c.logger.Error("Failed to get user groups", "error", err, "user", username)
		// Continue without groups rather than failing
	}
	user.Groups = groups

	return user, nil
}

func (c *LDAPClient) SearchUsers(ctx context.Context, filter string, limit int) ([]*LDAPUser, error) {
	conn, err := c.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	searchBase := c.config.UserSearchBase
	if searchBase == "" {
		searchBase = c.config.BaseDN
	}

	// Default filter to get all users if no specific filter provided
	searchFilter := "(&(objectClass=person))"
	if filter != "" {
		// Combine with custom filter
		searchFilter = fmt.Sprintf("(&(objectClass=person)%s)", filter)
	}

	searchRequest := ldap.NewSearchRequest(
		searchBase,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		limit,
		int(c.config.RequestTimeout.Seconds()),
		false,
		searchFilter,
		c.config.UserAttributes,
		nil,
	)

	sr, err := conn.Search(searchRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to search for users: %w", err)
	}

	users := make([]*LDAPUser, 0, len(sr.Entries))
	for _, entry := range sr.Entries {
		user := c.entryToUser(entry)
		if len(user.Groups) == 0 {
			if groups, err := c.getUserGroups(ctx, user.DN); err == nil {
				user.Groups = groups
			} else {
				c.logger.Debug("Failed to fetch user groups", "error", err, "user", user.Username)
			}
		}
		users = append(users, user)
	}

	return users, nil
}

func (c *LDAPClient) getUserGroups(ctx context.Context, userDN string) ([]string, error) {
	conn, err := c.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	searchBase := c.config.GroupSearchBase
	if searchBase == "" {
		searchBase = c.config.BaseDN
	}

	searchFilter := fmt.Sprintf(c.config.GroupFilter, ldap.EscapeFilter(userDN))

	searchRequest := ldap.NewSearchRequest(
		searchBase,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		0,
		int(c.config.RequestTimeout.Seconds()),
		false,
		searchFilter,
		[]string{"cn"},
		nil,
	)

	sr, err := conn.Search(searchRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to search for user groups: %w", err)
	}

	groups := make([]string, 0, len(sr.Entries))
	for _, entry := range sr.Entries {
		groupName := entry.GetAttributeValue("cn")
		if groupName != "" {
			groups = append(groups, groupName)
		}
	}

	return groups, nil
}

func (c *LDAPClient) GetAllGroups(ctx context.Context) ([]*LDAPGroup, error) {
	conn, err := c.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	searchBase := c.config.GroupSearchBase
	if searchBase == "" {
		searchBase = c.config.BaseDN
	}

	searchFilter := "(objectClass=groupOfUniqueNames)"

	searchRequest := ldap.NewSearchRequest(
		searchBase,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		0,
		int(c.config.RequestTimeout.Seconds()),
		false,
		searchFilter,
		c.config.GroupAttributes,
		nil,
	)

	sr, err := conn.Search(searchRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to search for groups: %w", err)
	}

	groups := make([]*LDAPGroup, 0, len(sr.Entries))
	for _, entry := range sr.Entries {
		group := &LDAPGroup{
			DN:          entry.DN,
			Name:        entry.GetAttributeValue("cn"),
			Description: entry.GetAttributeValue("description"),
			Members:     entry.GetAttributeValues("uniqueMember"),
		}
		groups = append(groups, group)
	}

	return groups, nil
}

func (c *LDAPClient) AuthenticateUser(ctx context.Context, username, password string) (*LDAPUser, error) {
	// First search for the user to get their DN
	user, err := c.SearchUser(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("user not found or search failed: %w", err)
	}

	// Try to bind with the user's credentials
	conn, err := ldap.DialURL(c.config.URL, ldap.DialWithTLSConfig(c.config.TLSConfig))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to LDAP server: %w", err)
	}
	defer conn.Close()

	err = conn.Bind(user.DN, password)
	if err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	return user, nil
}

func (c *LDAPClient) entryToUser(entry *ldap.Entry) *LDAPUser {
	attributes := make(map[string][]string)
	for _, attr := range entry.Attributes {
		attributes[attr.Name] = attr.Values
	}

	user := &LDAPUser{
		DN:          entry.DN,
		Username:    entry.GetAttributeValue("uid"),
		Email:       entry.GetAttributeValue("mail"),
		FirstName:   entry.GetAttributeValue("givenName"),
		LastName:    entry.GetAttributeValue("sn"),
		DisplayName: entry.GetAttributeValue("displayName"),
		Attributes:  attributes,
		IsActive:    true, // Assume active if found in LDAP
	}

	if memberOf, ok := attributes["memberOf"]; ok {
		groups := make([]string, 0, len(memberOf))
		for _, dn := range memberOf {
			if group := extractGroupNameFromDN(dn); group != "" {
				groups = append(groups, group)
			}
		}
		user.Groups = groups
	}

	// Generate display name if not present
	if user.DisplayName == "" && user.FirstName != "" && user.LastName != "" {
		user.DisplayName = fmt.Sprintf("%s %s", user.FirstName, user.LastName)
	}

	// Use cn as display name fallback
	if user.DisplayName == "" {
		user.DisplayName = entry.GetAttributeValue("cn")
	}

	return user
}

func extractGroupNameFromDN(dn string) string {
	parts := strings.Split(dn, ",")
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if strings.HasPrefix(strings.ToLower(trimmed), "cn=") {
			return strings.TrimPrefix(trimmed, "cn=")
		}
	}
	return dn
}

func (c *LDAPClient) IsUserInGroup(ctx context.Context, username, groupName string) (bool, error) {
	user, err := c.SearchUser(ctx, username)
	if err != nil {
		return false, err
	}

	for _, group := range user.Groups {
		if strings.EqualFold(group, groupName) {
			return true, nil
		}
	}

	return false, nil
}

func (c *LDAPClient) TestConnection(ctx context.Context) error {
	conn, err := c.connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	// Try a simple search to verify connection works
	searchRequest := ldap.NewSearchRequest(
		c.config.BaseDN,
		ldap.ScopeBaseObject,
		ldap.NeverDerefAliases,
		1,
		5, // 5 second timeout for test
		false,
		"(objectClass=*)",
		[]string{"objectClass"},
		nil,
	)

	_, err = conn.Search(searchRequest)
	return err
}
