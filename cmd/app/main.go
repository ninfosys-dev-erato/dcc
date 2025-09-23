package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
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
	"github.com/vektah/gqlparser/v2/ast"
	_ "github.com/lib/pq"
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
}

func initializeApplication(cfg *config.Config, log *logger.Logger) (*Application, func(), error) {
	log.Info("Initializing application components")

	dbConn, err := database.NewConnection(&cfg.Database, log)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Initialize auth service
	autheliaURL := os.Getenv("AUTHELIA_URL")
	if autheliaURL == "" {
		autheliaURL = "http://authelia:9091"
	}
	authService := auth.NewService(autheliaURL)
	authHandler := httpHandlers.NewAuthHandler(authService, log)

	// Initialize notice services
	noticeRepo := repository.NewNoticeRepository(dbConn.DB, log)
	noticeDomainService := noticeDomain.NewService(noticeRepo, log)
	noticeAppService := noticeApp.NewApplicationService(noticeDomainService, log)
	noticeAdapter := graphql.NewNoticeAdapter(noticeAppService)

	noticeH := noticeHandler.NewHandler(context.Background(), noticeAdapter)

	app := &Application{
		NoticeHandler: noticeH,
		AuthHandler:   authHandler,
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
	mux.Handle("/query", srv)
	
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
