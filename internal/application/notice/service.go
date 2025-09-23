package notice

import (
	"context"
	"fmt"

	"git.ninjainfosys.com/dcc/internal/domain/notice"
	"git.ninjainfosys.com/dcc/internal/infrastructure/logger"
	"github.com/google/uuid"
)

type ApplicationService struct {
	domainService *notice.Service
	logger        *logger.Logger
}

func NewApplicationService(domainService *notice.Service, logger *logger.Logger) *ApplicationService {
	return &ApplicationService{
		domainService: domainService,
		logger:        logger.WithModule("notice.application"),
	}
}

func (s *ApplicationService) CreateNotice(ctx context.Context, req CreateNoticeRequest) (*NoticeResponse, error) {
	s.logger.Info("Creating notice", "title", req.Title)

	cmd, err := req.ToDomainCommand()
	if err != nil {
		s.logger.Error("Invalid create notice request", "error", err)
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	entity, err := s.domainService.CreateNotice(ctx, cmd)
	if err != nil {
		s.logger.Error("Failed to create notice", "error", err)
		return nil, err
	}

	response := NoticeToResponse(entity)
	return &response, nil
}

func (s *ApplicationService) UpdateNotice(ctx context.Context, req UpdateNoticeRequest) (*NoticeResponse, error) {
	s.logger.Info("Updating notice", "id", req.ID)

	cmd, err := req.ToDomainCommand()
	if err != nil {
		s.logger.Error("Invalid update notice request", "error", err, "id", req.ID)
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	entity, err := s.domainService.UpdateNotice(ctx, cmd)
	if err != nil {
		s.logger.Error("Failed to update notice", "error", err, "id", req.ID)
		return nil, err
	}

	response := NoticeToResponse(entity)
	return &response, nil
}

func (s *ApplicationService) DeleteNotice(ctx context.Context, id string) error {
	s.logger.Info("Deleting notice", "id", id)

	noticeID, err := uuid.Parse(id)
	if err != nil {
		s.logger.Error("Invalid notice ID", "error", err, "id", id)
		return fmt.Errorf("invalid notice ID: %w", err)
	}

	if err := s.domainService.DeleteNotice(ctx, noticeID); err != nil {
		s.logger.Error("Failed to delete notice", "error", err, "id", id)
		return err
	}

	return nil
}

func (s *ApplicationService) ToggleNoticeStatus(ctx context.Context, id string) (*NoticeResponse, error) {
	s.logger.Info("Toggling notice status", "id", id)

	noticeID, err := uuid.Parse(id)
	if err != nil {
		s.logger.Error("Invalid notice ID", "error", err, "id", id)
		return nil, fmt.Errorf("invalid notice ID: %w", err)
	}

	entity, err := s.domainService.ToggleNoticeStatus(ctx, noticeID)
	if err != nil {
		s.logger.Error("Failed to toggle notice status", "error", err, "id", id)
		return nil, err
	}

	response := NoticeToResponse(entity)
	return &response, nil
}

func (s *ApplicationService) GetNotice(ctx context.Context, id string) (*NoticeResponse, error) {
	s.logger.Debug("Getting notice", "id", id)

	noticeID, err := uuid.Parse(id)
	if err != nil {
		s.logger.Error("Invalid notice ID", "error", err, "id", id)
		return nil, fmt.Errorf("invalid notice ID: %w", err)
	}

	entity, err := s.domainService.GetNotice(ctx, noticeID)
	if err != nil {
		s.logger.Error("Failed to get notice", "error", err, "id", id)
		return nil, err
	}

	response := NoticeToResponse(entity)
	return &response, nil
}

func (s *ApplicationService) GetNotices(ctx context.Context, filter NoticeFilter) (*PaginatedNoticesResponse, error) {
	s.logger.Debug("Getting notices", "filter", filter)

	limit := filter.Limit
	if limit == 0 {
		limit = 50 // Default limit
	}

	domainFilter := filter.ToDomainFilter()
	entities, err := s.domainService.GetNotices(ctx, domainFilter, limit, filter.Offset)
	if err != nil {
		s.logger.Error("Failed to get notices", "error", err)
		return nil, err
	}

	// In a real application, you'd also get the total count
	response := &PaginatedNoticesResponse{
		Notices: NoticesToResponse(entities),
		Total:   int64(len(entities)), // This should be the actual count from repository
		Limit:   limit,
		Offset:  filter.Offset,
	}

	return response, nil
}

func (s *ApplicationService) GetActiveNotices(ctx context.Context) ([]NoticeResponse, error) {
	s.logger.Debug("Getting active notices")

	entities, err := s.domainService.GetActiveNotices(ctx)
	if err != nil {
		s.logger.Error("Failed to get active notices", "error", err)
		return nil, err
	}

	return NoticesToResponse(entities), nil
}

func (s *ApplicationService) GetNoticesByCategory(ctx context.Context, category string) ([]NoticeResponse, error) {
	s.logger.Debug("Getting notices by category", "category", category)

	domainCategory := notice.Category(category)
	if !domainCategory.IsValid() {
		s.logger.Error("Invalid category", "category", category)
		return nil, fmt.Errorf("invalid category: %s", category)
	}

	entities, err := s.domainService.GetNoticesByCategory(ctx, domainCategory)
	if err != nil {
		s.logger.Error("Failed to get notices by category", "error", err, "category", category)
		return nil, err
	}

	return NoticesToResponse(entities), nil
}

func (s *ApplicationService) GetUrgentNotices(ctx context.Context) ([]NoticeResponse, error) {
	s.logger.Debug("Getting urgent notices")

	entities, err := s.domainService.GetUrgentNotices(ctx)
	if err != nil {
		s.logger.Error("Failed to get urgent notices", "error", err)
		return nil, err
	}

	return NoticesToResponse(entities), nil
}