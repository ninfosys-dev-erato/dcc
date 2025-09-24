package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	OpenFGA  OpenFGAConfig
	Auth     AuthConfig
	Server   ServerConfig
}

type AppConfig struct {
	Name        string
	Environment string
	Version     string
	LogLevel    string
}

type DatabaseConfig struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

type OpenFGAConfig struct {
	StoreID string
	APIHost string
}

type AuthConfig struct {
	AutheliaURL string
	AdminGroups []string
	Session     SessionConfig
	LDAP        LDAPConfig
}

type ServerConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

type SessionConfig struct {
	CookieName        string
	Domain            string
	Secure            bool
	HTTPOnly          bool
	Timeout           time.Duration
	RememberMeTimeout time.Duration
}

type LDAPConfig struct {
	Enabled           bool
	URL               string
	BaseDN            string
	BindDN            string
	BindPassword      string
	UserSearchBase    string
	GroupSearchBase   string
	UserFilter        string
	GroupFilter       string
	UseTLS            bool
	SkipTLSVerify     bool
	ConnectionTimeout time.Duration
	RequestTimeout    time.Duration
}

func Load() *Config {
	return &Config{
		App: AppConfig{
			Name:        getEnv("APP_NAME", "DCC"),
			Environment: getEnv("ENV", "development"),
			Version:     getEnv("APP_VERSION", "1.0.0"),
			LogLevel:    getEnv("LOG_LEVEL", "info"),
		},
		Database: DatabaseConfig{
			URL:             getEnv("DATABASE_URL", ""),
			MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", "5m"),
			ConnMaxIdleTime: getEnvDuration("DB_CONN_MAX_IDLE_TIME", "5m"),
		},
		OpenFGA: OpenFGAConfig{
			StoreID: getEnv("OPENFGA_STORE_ID", ""),
			APIHost: getEnv("OPENFGA_API_HOST", "http://openfga:8080"),
		},
		Auth: AuthConfig{
			AutheliaURL: getEnv("AUTHELIA_URL", "http://authelia:9091"),
			AdminGroups: getEnvStringSlice("AUTH_ADMIN_GROUPS", []string{"admins", "administrators"}),
			Session: SessionConfig{
				CookieName:        getEnv("AUTH_SESSION_COOKIE_NAME", "authelia_session"),
				Domain:            getEnv("AUTH_SESSION_COOKIE_DOMAIN", ".dcc.local"),
				Secure:            getEnvBool("AUTH_SESSION_COOKIE_SECURE", true),
				HTTPOnly:          getEnvBool("AUTH_SESSION_COOKIE_HTTP_ONLY", true),
				Timeout:           getEnvDuration("AUTH_SESSION_TIMEOUT", "24h"),
				RememberMeTimeout: getEnvDuration("AUTH_SESSION_REMEMBER_ME_TIMEOUT", "168h"),
			},
			LDAP: LDAPConfig{
				Enabled:           getEnvBool("LDAP_ENABLED", true),
				URL:               getEnv("LDAP_URL", "ldap://lldap:3890"),
				BaseDN:            getEnv("LDAP_BASE_DN", "dc=dcc,dc=local"),
				BindDN:            getEnv("LDAP_BIND_DN", "uid=admin,ou=people,dc=dcc,dc=local"),
				BindPassword:      getEnv("LDAP_BIND_PASSWORD", "admin123"),
				UserSearchBase:    getEnv("LDAP_USER_SEARCH_BASE", "ou=people,dc=dcc,dc=local"),
				GroupSearchBase:   getEnv("LDAP_GROUP_SEARCH_BASE", "ou=groups,dc=dcc,dc=local"),
				UserFilter:        getEnv("LDAP_USER_FILTER", "(&(objectClass=person)(uid=%s))"),
				GroupFilter:       getEnv("LDAP_GROUP_FILTER", "(&(objectClass=groupOfNames)(member=%s))"),
				UseTLS:            getEnvBool("LDAP_USE_TLS", false),
				SkipTLSVerify:     getEnvBool("LDAP_SKIP_TLS_VERIFY", true),
				ConnectionTimeout: getEnvDuration("LDAP_CONNECTION_TIMEOUT", "30s"),
				RequestTimeout:    getEnvDuration("LDAP_REQUEST_TIMEOUT", "30s"),
			},
		},
		Server: ServerConfig{
			Port:            getEnv("PORT", "8081"),
			ReadTimeout:     getEnvDuration("SERVER_READ_TIMEOUT", "10s"),
			WriteTimeout:    getEnvDuration("SERVER_WRITE_TIMEOUT", "10s"),
			ShutdownTimeout: getEnvDuration("SERVER_SHUTDOWN_TIMEOUT", "5s"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		switch strings.ToLower(value) {
		case "1", "true", "yes", "y":
			return true
		case "0", "false", "no", "n":
			return false
		}
	}
	return defaultValue
}

func getEnvStringSlice(key string, defaultValue []string) []string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		parts := strings.Split(value, ",")
		result := make([]string, 0, len(parts))
		for _, part := range parts {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				result = append(result, trimmed)
			}
		}
		if len(result) > 0 {
			return result
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue string) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	if duration, err := time.ParseDuration(defaultValue); err == nil {
		return duration
	}
	return time.Second * 30
}
