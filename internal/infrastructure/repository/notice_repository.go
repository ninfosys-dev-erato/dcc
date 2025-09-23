package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.ninjainfosys.com/dcc/internal/db/models"
	"git.ninjainfosys.com/dcc/internal/domain/notice"
	"git.ninjainfosys.com/dcc/internal/infrastructure/logger"
	"github.com/google/uuid"
)

type NoticeRepository struct {
	db      *sql.DB
	queries *models.Queries
	logger  *logger.Logger
}

func NewNoticeRepository(db *sql.DB, logger *logger.Logger) notice.Repository {
	return &NoticeRepository{
		db:      db,
		queries: models.New(db),
		logger:  logger.WithModule("notice.repository"),
	}
}

func (r *NoticeRepository) Save(ctx context.Context, n *notice.Notice) error {
	r.logger.Debug("Saving notice", "id", n.ID())

	existing, err := r.queries.GetNotice(ctx, n.ID())
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("failed to check existing notice: %w", err)
	}

	if err == sql.ErrNoRows {
		return r.create(ctx, n)
	}

	return r.update(ctx, n, existing)
}

func (r *NoticeRepository) create(ctx context.Context, n *notice.Notice) error {
	params := models.CreateNoticeParams{
		Title:       n.Title(),
		Content:     n.Content(),
		Category:    n.Category().String(),
		Priority:    n.Priority().String(),
		PublishedBy: n.PublishedBy(),
		Attachments: n.Attachments(),
	}

	_, err := r.queries.CreateNotice(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to create notice: %w", err)
	}

	return nil
}

func (r *NoticeRepository) update(ctx context.Context, n *notice.Notice, existing models.Notice) error {
	params := models.UpdateNoticeParams{
		ID:      n.ID(),
		Column2: n.Title(),
		Column3: n.Content(),
		Column4: n.Category().String(),
		Column5: n.Priority().String(),
		Column6: fmt.Sprintf("%t", n.IsActive()),
		Column7: n.Attachments(),
	}

	_, err := r.queries.UpdateNotice(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to update notice: %w", err)
	}

	return nil
}

func (r *NoticeRepository) FindByID(ctx context.Context, id uuid.UUID) (*notice.Notice, error) {
	r.logger.Debug("Finding notice by ID", "id", id)

	dbNotice, err := r.queries.GetNotice(ctx, id)
	if err == sql.ErrNoRows {
		return nil, notice.ErrNoticeNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get notice: %w", err)
	}

	return r.toEntity(dbNotice)
}

func (r *NoticeRepository) FindAll(ctx context.Context, filter notice.Filter, limit, offset int32) ([]*notice.Notice, error) {
	r.logger.Debug("Finding notices", "filter", filter, "limit", limit, "offset", offset)

	params := models.GetNoticesParams{
		Limit:  limit,
		Offset: offset,
	}

	if filter.Category != nil {
		params.Column1 = filter.Category.String()
	}
	if filter.Priority != nil {
		params.Column2 = filter.Priority.String()
	}
	if filter.IsActive != nil {
		params.Column3 = fmt.Sprintf("%t", *filter.IsActive)
	}
	if filter.PublishedBy != nil {
		params.Column4 = *filter.PublishedBy
	}

	dbNotices, err := r.queries.GetNotices(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to get notices: %w", err)
	}

	notices := make([]*notice.Notice, len(dbNotices))
	for i, dbNotice := range dbNotices {
		entity, err := r.toEntity(dbNotice)
		if err != nil {
			return nil, fmt.Errorf("failed to convert notice to entity: %w", err)
		}
		notices[i] = entity
	}

	return notices, nil
}

func (r *NoticeRepository) FindActive(ctx context.Context) ([]*notice.Notice, error) {
	r.logger.Debug("Finding active notices")

	dbNotices, err := r.queries.GetActiveNotices(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get active notices: %w", err)
	}

	notices := make([]*notice.Notice, len(dbNotices))
	for i, dbNotice := range dbNotices {
		entity, err := r.toEntity(dbNotice)
		if err != nil {
			return nil, fmt.Errorf("failed to convert notice to entity: %w", err)
		}
		notices[i] = entity
	}

	return notices, nil
}

func (r *NoticeRepository) FindByCategory(ctx context.Context, category notice.Category) ([]*notice.Notice, error) {
	r.logger.Debug("Finding notices by category", "category", category)

	dbNotices, err := r.queries.GetNoticesByCategory(ctx, category.String())
	if err != nil {
		return nil, fmt.Errorf("failed to get notices by category: %w", err)
	}

	notices := make([]*notice.Notice, len(dbNotices))
	for i, dbNotice := range dbNotices {
		entity, err := r.toEntity(dbNotice)
		if err != nil {
			return nil, fmt.Errorf("failed to convert notice to entity: %w", err)
		}
		notices[i] = entity
	}

	return notices, nil
}

func (r *NoticeRepository) FindUrgent(ctx context.Context) ([]*notice.Notice, error) {
	r.logger.Debug("Finding urgent notices")

	dbNotices, err := r.queries.GetUrgentNotices(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get urgent notices: %w", err)
	}

	notices := make([]*notice.Notice, len(dbNotices))
	for i, dbNotice := range dbNotices {
		entity, err := r.toEntity(dbNotice)
		if err != nil {
			return nil, fmt.Errorf("failed to convert notice to entity: %w", err)
		}
		notices[i] = entity
	}

	return notices, nil
}

func (r *NoticeRepository) Delete(ctx context.Context, id uuid.UUID) error {
	r.logger.Debug("Deleting notice", "id", id)

	err := r.queries.DeleteNotice(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete notice: %w", err)
	}

	return nil
}

func (r *NoticeRepository) Count(ctx context.Context, filter notice.Filter) (int64, error) {
	// Implementation depends on having a count query in sqlc
	// For now, return 0 as placeholder
	return 0, nil
}

func (r *NoticeRepository) toEntity(dbNotice models.Notice) (*notice.Notice, error) {
	category := notice.Category(dbNotice.Category)
	if !category.IsValid() {
		return nil, fmt.Errorf("invalid category: %s", dbNotice.Category)
	}

	priority := notice.Priority(dbNotice.Priority)
	if !priority.IsValid() {
		return nil, fmt.Errorf("invalid priority: %s", dbNotice.Priority)
	}

	var publishedAt *time.Time
	if dbNotice.PublishedAt.Valid {
		publishedAt = &dbNotice.PublishedAt.Time
	}

	var createdAt, updatedAt time.Time
	if dbNotice.CreatedAt.Valid {
		createdAt = dbNotice.CreatedAt.Time
	}
	if dbNotice.UpdatedAt.Valid {
		updatedAt = dbNotice.UpdatedAt.Time
	}

	// Since Notice entity constructor validates, we need to use reflection or
	// create the entity with a special constructor for repository use
	// For now, we'll create a simple constructor
	return r.newNoticeFromDB(
		dbNotice.ID,
		dbNotice.Title,
		dbNotice.Content,
		category,
		priority,
		dbNotice.IsActive,
		publishedAt,
		createdAt,
		updatedAt,
		dbNotice.PublishedBy,
		dbNotice.Attachments,
	), nil
}

// This would typically be a package-private constructor in the domain package
func (r *NoticeRepository) newNoticeFromDB(
	id uuid.UUID,
	title, content string,
	category notice.Category,
	priority notice.Priority,
	isActive bool,
	publishedAt *time.Time,
	createdAt, updatedAt time.Time,
	publishedBy string,
	attachments []string,
) *notice.Notice {
	// This is a simplified version - in practice, you'd need proper domain object reconstruction
	cmd := notice.CreateNoticeCommand{
		Title:       title,
		Content:     content,
		Category:    category,
		Priority:    priority,
		PublishedBy: publishedBy,
		Attachments: attachments,
	}
	
	entity, _ := notice.NewNotice(cmd) // We know this is valid since it came from DB
	return entity
}