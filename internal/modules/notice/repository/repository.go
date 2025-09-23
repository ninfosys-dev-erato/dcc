package repository

import (
	"context"
	"database/sql"
	"time"

	"git.ninjainfosys.com/dcc/internal/db/models"
	"git.ninjainfosys.com/dcc/internal/dto"
	"git.ninjainfosys.com/dcc/internal/modules/notice"
	"github.com/google/uuid"
)

type repository struct {
	db      *sql.DB
	queries *models.Queries
}

func NewRepository(db *sql.DB) notice.Repository {
	return &repository{
		db:      db,
		queries: models.New(db),
	}
}

func (r *repository) CreateNotice(ctx context.Context, input dto.NewNotice) (*dto.Notice, error) {
	params := models.CreateNoticeParams{
		Title:       input.Title,
		Content:     input.Content,
		Category:    input.Category.String(),
		Priority:    input.Priority.String(),
		PublishedBy: input.PublishedBy,
		Attachments: input.Attachments,
	}

	notice, err := r.queries.CreateNotice(ctx, params)
	if err != nil {
		return nil, err
	}

	return dbNoticeToDTO(notice), nil
}

func (r *repository) UpdateNotice(ctx context.Context, input dto.UpdateNotice) (*dto.Notice, error) {
	id, err := uuid.Parse(input.ID)
	if err != nil {
		return nil, err
	}

	params := models.UpdateNoticeParams{
		ID: id,
		Column2: "",
		Column3: "",
		Column4: "",
		Column5: "",
		Column6: "",
		Column7: []string{},
	}

	if input.Title != nil {
		params.Column2 = *input.Title
	}
	if input.Content != nil {
		params.Column3 = *input.Content
	}
	if input.Category != nil {
		params.Column4 = input.Category.String()
	}
	if input.Priority != nil {
		params.Column5 = input.Priority.String()
	}
	if input.IsActive != nil {
		if *input.IsActive {
			params.Column6 = "true"
		} else {
			params.Column6 = "false"
		}
	}
	if input.Attachments != nil {
		params.Column7 = input.Attachments
	}

	notice, err := r.queries.UpdateNotice(ctx, params)
	if err != nil {
		return nil, err
	}

	return dbNoticeToDTO(notice), nil
}

func (r *repository) DeleteNotice(ctx context.Context, id string) (bool, error) {
	noticeID, err := uuid.Parse(id)
	if err != nil {
		return false, err
	}

	err = r.queries.DeleteNotice(ctx, noticeID)
	return err == nil, err
}

func (r *repository) ToggleNoticeStatus(ctx context.Context, id string) (*dto.Notice, error) {
	noticeID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	notice, err := r.queries.ToggleNoticeStatus(ctx, noticeID)
	if err != nil {
		return nil, err
	}

	return dbNoticeToDTO(notice), nil
}

func (r *repository) GetNotices(ctx context.Context, filter *dto.NoticeFilter, limit *int32, offset *int32) ([]*dto.Notice, error) {
	var categoryFilter string
	var priorityFilter string
	var isActiveFilter string
	var publishedByFilter string

	if filter != nil {
		if filter.Category != nil {
			categoryFilter = filter.Category.String()
		}
		if filter.Priority != nil {
			priorityFilter = filter.Priority.String()
		}
		if filter.IsActive != nil {
			if *filter.IsActive {
				isActiveFilter = "true"
			} else {
				isActiveFilter = "false"
			}
		}
		if filter.PublishedBy != nil {
			publishedByFilter = *filter.PublishedBy
		}
	}

	limitVal := int32(50) // default limit
	if limit != nil {
		limitVal = *limit
	}

	offsetVal := int32(0) // default offset
	if offset != nil {
		offsetVal = *offset
	}

	params := models.GetNoticesParams{
		Column1: categoryFilter,
		Column2: priorityFilter,
		Column3: isActiveFilter,
		Column4: publishedByFilter,
		Limit:   limitVal,
		Offset:  offsetVal,
	}

	notices, err := r.queries.GetNotices(ctx, params)
	if err != nil {
		return nil, err
	}

	result := make([]*dto.Notice, len(notices))
	for i, notice := range notices {
		result[i] = dbNoticeToDTO(notice)
	}

	return result, nil
}

func (r *repository) GetNotice(ctx context.Context, id string) (*dto.Notice, error) {
	noticeID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	notice, err := r.queries.GetNotice(ctx, noticeID)
	if err != nil {
		return nil, err
	}

	return dbNoticeToDTO(notice), nil
}

func (r *repository) GetActiveNotices(ctx context.Context) ([]*dto.Notice, error) {
	notices, err := r.queries.GetActiveNotices(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*dto.Notice, len(notices))
	for i, notice := range notices {
		result[i] = dbNoticeToDTO(notice)
	}

	return result, nil
}

func (r *repository) GetNoticesByCategory(ctx context.Context, category dto.NoticeCategory) ([]*dto.Notice, error) {
	notices, err := r.queries.GetNoticesByCategory(ctx, category.String())
	if err != nil {
		return nil, err
	}

	result := make([]*dto.Notice, len(notices))
	for i, notice := range notices {
		result[i] = dbNoticeToDTO(notice)
	}

	return result, nil
}

func (r *repository) GetUrgentNotices(ctx context.Context) ([]*dto.Notice, error) {
	notices, err := r.queries.GetUrgentNotices(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*dto.Notice, len(notices))
	for i, notice := range notices {
		result[i] = dbNoticeToDTO(notice)
	}

	return result, nil
}

func dbNoticeToDTO(dbNotice models.Notice) *dto.Notice {
	var category dto.NoticeCategory
	category.UnmarshalGQL(dbNotice.Category)

	var priority dto.NoticePriority
	priority.UnmarshalGQL(dbNotice.Priority)

	var publishedAt, createdAt, updatedAt string
	if dbNotice.PublishedAt.Valid {
		publishedAt = dbNotice.PublishedAt.Time.Format(time.RFC3339)
	}
	if dbNotice.CreatedAt.Valid {
		createdAt = dbNotice.CreatedAt.Time.Format(time.RFC3339)
	}
	if dbNotice.UpdatedAt.Valid {
		updatedAt = dbNotice.UpdatedAt.Time.Format(time.RFC3339)
	}

	return &dto.Notice{
		ID:          dbNotice.ID.String(),
		Title:       dbNotice.Title,
		Content:     dbNotice.Content,
		Category:    category,
		Priority:    priority,
		IsActive:    dbNotice.IsActive,
		PublishedAt: publishedAt,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
		PublishedBy: dbNotice.PublishedBy,
		Attachments: dbNotice.Attachments,
	}
}