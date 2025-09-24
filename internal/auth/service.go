package auth

import "log/slog"

// Service is the primary authentication service exposed to the rest of the application.
type Service = EnhancedService

// NewService constructs a Service using the provided configuration and logger.
func NewService(config *ServiceConfig, logger *slog.Logger) *Service {
	return NewEnhancedService(config, logger)
}
