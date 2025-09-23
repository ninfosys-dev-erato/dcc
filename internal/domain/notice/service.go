package notice

import (
	"context"
	"fmt"

	"git.ninjainfosys.com/dcc/internal/infrastructure/logger"
	"github.com/google/uuid"
)

type Service struct {
	repo   Repository
	logger *logger.Logger
}

func NewService(repo Repository, logger *logger.Logger) *Service {
	return &Service{
		repo:   repo,
		logger: logger.WithModule("notice.service"),
	}
}

func (s *Service) CreateNotice(ctx context.Context, cmd CreateNoticeCommand) (*Notice, error) {
	s.logger.Info("Creating notice", "title", cmd.Title, "category", cmd.Category, "priority", cmd.Priority)

	notice, err := NewNotice(cmd)
	if err != nil {
		s.logger.Error("Failed to create notice entity", "error", err)
		return nil, fmt.Errorf("failed to create notice: %w", err)
	}

	if err := s.repo.Save(ctx, notice); err != nil {
		s.logger.Error("Failed to save notice", "error", err, "id", notice.ID())
		return nil, fmt.Errorf("failed to save notice: %w", err)
	}

	s.logger.Info("Notice created successfully", "id", notice.ID(), "title", notice.Title())
	return notice, nil
}

func (s *Service) UpdateNotice(ctx context.Context, cmd UpdateNoticeCommand) (*Notice, error) {
	s.logger.Info("Updating notice", "id", cmd.ID)

	notice, err := s.repo.FindByID(ctx, cmd.ID)
	if err != nil {
		s.logger.Error("Failed to find notice for update", "error", err, "id", cmd.ID)
		return nil, fmt.Errorf("failed to find notice: %w", err)
	}

	if err := notice.Update(cmd); err != nil {
		s.logger.Error("Failed to update notice entity", "error", err, "id", cmd.ID)
		return nil, fmt.Errorf("failed to update notice: %w", err)
	}

	if err := s.repo.Save(ctx, notice); err != nil {
		s.logger.Error("Failed to save updated notice", "error", err, "id", cmd.ID)
		return nil, fmt.Errorf("failed to save updated notice: %w", err)
	}

	s.logger.Info("Notice updated successfully", "id", notice.ID())
	return notice, nil
}

func (s *Service) DeleteNotice(ctx context.Context, id uuid.UUID) error {
	s.logger.Info("Deleting notice", "id", id)

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete notice", "error", err, "id", id)
		return fmt.Errorf("failed to delete notice: %w", err)
	}

	s.logger.Info("Notice deleted successfully", "id", id)
	return nil
}

func (s *Service) ToggleNoticeStatus(ctx context.Context, id uuid.UUID) (*Notice, error) {
	s.logger.Info("Toggling notice status", "id", id)

	notice, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to find notice for status toggle", "error", err, "id", id)
		return nil, fmt.Errorf("failed to find notice: %w", err)
	}

	notice.ToggleStatus()

	if err := s.repo.Save(ctx, notice); err != nil {
		s.logger.Error("Failed to save notice after status toggle", "error", err, "id", id)
		return nil, fmt.Errorf("failed to save notice: %w", err)
	}

	s.logger.Info("Notice status toggled successfully", "id", id, "is_active", notice.IsActive())
	return notice, nil
}

func (s *Service) GetNotice(ctx context.Context, id uuid.UUID) (*Notice, error) {
	s.logger.Debug("Getting notice", "id", id)

	notice, err := s.repo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to find notice", "error", err, "id", id)
		return nil, fmt.Errorf("failed to find notice: %w", err)
	}

	return notice, nil
}

func (s *Service) GetNotices(ctx context.Context, filter Filter, limit, offset int32) ([]*Notice, error) {
	s.logger.Debug("Getting notices", "filter", filter, "limit", limit, "offset", offset)

	notices, err := s.repo.FindAll(ctx, filter, limit, offset)
	if err != nil {
		s.logger.Error("Failed to find notices", "error", err)
		return nil, fmt.Errorf("failed to find notices: %w", err)
	}

	return notices, nil
}

func (s *Service) GetActiveNotices(ctx context.Context) ([]*Notice, error) {
	s.logger.Debug("Getting active notices")

	notices, err := s.repo.FindActive(ctx)
	if err != nil {
		s.logger.Error("Failed to find active notices", "error", err)
		return nil, fmt.Errorf("failed to find active notices: %w", err)
	}

	return notices, nil
}

func (s *Service) GetNoticesByCategory(ctx context.Context, category Category) ([]*Notice, error) {
	s.logger.Debug("Getting notices by category", "category", category)

	notices, err := s.repo.FindByCategory(ctx, category)
	if err != nil {
		s.logger.Error("Failed to find notices by category", "error", err, "category", category)
		return nil, fmt.Errorf("failed to find notices by category: %w", err)
	}

	return notices, nil
}

func (s *Service) GetUrgentNotices(ctx context.Context) ([]*Notice, error) {
	s.logger.Debug("Getting urgent notices")

	notices, err := s.repo.FindUrgent(ctx)
	if err != nil {
		s.logger.Error("Failed to find urgent notices", "error", err)
		return nil, fmt.Errorf("failed to find urgent notices: %w", err)
	}

	return notices, nil
}