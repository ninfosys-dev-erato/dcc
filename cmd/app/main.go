package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"git.ninjainfosys.com/dcc/graph/generated"
	graph "git.ninjainfosys.com/dcc/graph/resolver"
	noticeApp "git.ninjainfosys.com/dcc/internal/application/notice"
	"git.ninjainfosys.com/dcc/internal/auth"
	"git.ninjainfosys.com/dcc/internal/config"
	noticeDomain "git.ninjainfosys.com/dcc/internal/domain/notice"
	"git.ninjainfosys.com/dcc/internal/infrastructure/database"
	"git.ninjainfosys.com/dcc/internal/infrastructure/logger"
	"git.ninjainfosys.com/dcc/internal/infrastructure/repository"
	"git.ninjainfosys.com/dcc/internal/interfaces/graphql"
	httpHandlers "git.ninjainfosys.com/dcc/internal/interfaces/http"
	"git.ninjainfosys.com/dcc/internal/modules/notice"
	noticeHandler "git.ninjainfosys.com/dcc/internal/modules/notice/handler/graphql"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/vektah/gqlparser/v2/ast"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()
	logger := logger.New(cfg.App.LogLevel)

	logger.Info("Starting DCC application",
		"name", cfg.App.Name,
		"version", cfg.App.Version,
		"environment", cfg.App.Environment,
		"port", cfg.Server.Port,
	)

	app, cleanup, err := initializeApplication(cfg, logger)
	if err != nil {
		logger.Error("Failed to initialize application", "error", err)
		os.Exit(1)
	}
	defer cleanup()

	server := setupServer(app, cfg, logger)

	if err := runServer(server, cfg, logger); err != nil {
		logger.Error("Server failed", "error", err)
		os.Exit(1)
	}
}

type Application struct {
	NoticeHandler notice.Handler
	AuthHandler   *httpHandlers.AuthHandler
	AuthService   *auth.Service
	SessionConfig config.SessionConfig
}

func initializeApplication(cfg *config.Config, log *logger.Logger) (*Application, func(), error) {
	log.Info("Initializing application components")

	dbConn, err := database.NewConnection(&cfg.Database, log)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Initialize auth service
	authServiceConfig := &auth.ServiceConfig{
		SessionTimeout:        cfg.Auth.Session.Timeout,
		RememberMeTimeout:     cfg.Auth.Session.RememberMeTimeout,
		SessionCookieName:     cfg.Auth.Session.CookieName,
		SessionCookieDomain:   cfg.Auth.Session.Domain,
		SessionCookieSecure:   cfg.Auth.Session.Secure,
		SessionCookieHTTPOnly: cfg.Auth.Session.HTTPOnly,
		AutheliaURL:           cfg.Auth.AutheliaURL,
		AdminGroups:           cfg.Auth.AdminGroups,
	}

	if cfg.Auth.LDAP.Enabled {
		ldapConfig := &auth.LDAPConfig{
			URL:               cfg.Auth.LDAP.URL,
			BaseDN:            cfg.Auth.LDAP.BaseDN,
			UserSearchBase:    cfg.Auth.LDAP.UserSearchBase,
			GroupSearchBase:   cfg.Auth.LDAP.GroupSearchBase,
			BindDN:            cfg.Auth.LDAP.BindDN,
			BindPassword:      cfg.Auth.LDAP.BindPassword,
			UserFilter:        cfg.Auth.LDAP.UserFilter,
			GroupFilter:       cfg.Auth.LDAP.GroupFilter,
			ConnectionTimeout: cfg.Auth.LDAP.ConnectionTimeout,
			RequestTimeout:    cfg.Auth.LDAP.RequestTimeout,
		}

		if cfg.Auth.LDAP.UseTLS {
			ldapConfig.TLSConfig = &tls.Config{InsecureSkipVerify: cfg.Auth.LDAP.SkipTLSVerify}
		}

		authServiceConfig.LDAPConfig = ldapConfig
	}

	authService := auth.NewService(authServiceConfig, log.Logger)
	authHandler := httpHandlers.NewAuthHandler(authService, log, cfg.Auth.Session)

	// Initialize notice services
	noticeRepo := repository.NewNoticeRepository(dbConn.DB, log)
	noticeDomainService := noticeDomain.NewService(noticeRepo, log)
	noticeAppService := noticeApp.NewApplicationService(noticeDomainService, log)
	noticeAdapter := graphql.NewNoticeAdapter(noticeAppService)

	noticeH := noticeHandler.NewHandler(context.Background(), noticeAdapter)

	app := &Application{
		NoticeHandler: noticeH,
		AuthHandler:   authHandler,
		AuthService:   authService,
		SessionConfig: cfg.Auth.Session,
	}

	cleanup := func() {
		log.Info("Cleaning up application resources")
		if err := dbConn.Close(); err != nil {
			log.Error("Failed to close database connection", "error", err)
		}
	}

	log.Info("Application components initialized successfully")
	return app, cleanup, nil
}

func setupServer(app *Application, cfg *config.Config, log *logger.Logger) *http.Server {
	log.Info("Setting up GraphQL server")

	srv := handler.New(generated.NewExecutableSchema(generated.Config{
		Resolvers: &graph.Resolver{
			NoticeHandler: app.NoticeHandler,
			AuthService:   app.AuthService,
		},
	}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	mux := http.NewServeMux()

	// Authentication endpoints (must be registered before catch-all routes)
	mux.HandleFunc("/auth/api/login", app.AuthHandler.Login)
	mux.HandleFunc("/auth/api/logout", app.AuthHandler.Logout)
	mux.HandleFunc("/auth/api/user", app.AuthHandler.GetUser)
	mux.HandleFunc("/auth/api/validate", app.AuthHandler.ValidateSession)

	// Health check
	mux.HandleFunc("/health", healthCheckHandler(log))

	// GraphQL endpoints
	mux.Handle("/playground", playground.Handler("GraphQL playground", "/query"))
	mux.Handle("/query", withGraphAuthContext(app, log, srv))

	// Redirect root to playground for development
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/playground", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})

	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      mux,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	return server
}

func withGraphAuthContext(app *Application, log *logger.Logger, srv *handler.Server) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := auth.WithClientMetadata(r.Context(), graphClientIP(r), r.UserAgent())

		if app.AuthService != nil && app.SessionConfig.CookieName != "" {
			if cookie, err := r.Cookie(app.SessionConfig.CookieName); err == nil {
				user, validateErr := app.AuthService.ValidateSession(ctx, cookie.Value)
				if validateErr == nil {
					ctx = auth.WithUser(ctx, user)
					ctx = auth.WithSessionID(ctx, cookie.Value)
				} else {
					if errors.Is(validateErr, auth.ErrSessionExpired) || errors.Is(validateErr, auth.ErrSessionNotFound) {
						clearSessionCookie(w, app.SessionConfig)
					} else {
						log.Debug("Graph session validation failed", "error", validateErr)
					}
				}
			}
		}

		r = r.WithContext(ctx)
		srv.ServeHTTP(w, r)
	})
}

func graphClientIP(r *http.Request) string {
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

func clearSessionCookie(w http.ResponseWriter, cfg config.SessionConfig) {
	cookie := &http.Cookie{
		Name:     cfg.CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Secure:   cfg.Secure,
		HttpOnly: cfg.HTTPOnly,
		SameSite: http.SameSiteLaxMode,
	}
	if cfg.Domain != "" {
		cookie.Domain = cfg.Domain
	}
	http.SetCookie(w, cookie)
}

func healthCheckHandler(log *logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"healthy","timestamp":"%s"}`, time.Now().Format(time.RFC3339))
	}
}

func runServer(server *http.Server, cfg *config.Config, log *logger.Logger) error {
	idleConnsClosed := make(chan struct{})

	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		log.Info("Received shutdown signal, starting graceful shutdown")

		ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Error("Server shutdown error", "error", err)
		}
		close(idleConnsClosed)
	}()

	log.Info("Server starting",
		"addr", server.Addr,
		"graphql_playground", fmt.Sprintf("http://localhost%s/", server.Addr),
		"graphql_endpoint", fmt.Sprintf("http://localhost%s/query", server.Addr),
		"health_check", fmt.Sprintf("http://localhost%s/health", server.Addr),
	)

	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		return fmt.Errorf("server failed to start: %w", err)
	}

	<-idleConnsClosed
	log.Info("Server stopped gracefully")
	return nil
}
