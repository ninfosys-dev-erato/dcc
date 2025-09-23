package notice

import (
	"time"

	"git.ninjainfosys.com/dcc/internal/domain/notice"
	"github.com/google/uuid"
)

type CreateNoticeRequest struct {
	Title       string   `json:"title" validate:"required,min=1,max=200"`
	Content     string   `json:"content" validate:"required,min=1"`
	Category    string   `json:"category" validate:"required,oneof=GENERAL URGENT PUBLIC_NOTICE TENDER RECRUITMENT EVENT POLICY SERVICE_UPDATE"`
	Priority    string   `json:"priority" validate:"required,oneof=LOW MEDIUM HIGH CRITICAL"`
	PublishedBy string   `json:"publishedBy" validate:"required"`
	Attachments []string `json:"attachments,omitempty"`
}

func (r CreateNoticeRequest) ToDomainCommand() (notice.CreateNoticeCommand, error) {
	category := notice.Category(r.Category)
	priority := notice.Priority(r.Priority)

	return notice.CreateNoticeCommand{
		Title:       r.Title,
		Content:     r.Content,
		Category:    category,
		Priority:    priority,
		PublishedBy: r.PublishedBy,
		Attachments: r.Attachments,
	}, nil
}

type UpdateNoticeRequest struct {
	ID          string    `json:"id" validate:"required,uuid"`
	Title       *string   `json:"title,omitempty" validate:"omitempty,min=1,max=200"`
	Content     *string   `json:"content,omitempty" validate:"omitempty,min=1"`
	Category    *string   `json:"category,omitempty" validate:"omitempty,oneof=GENERAL URGENT PUBLIC_NOTICE TENDER RECRUITMENT EVENT POLICY SERVICE_UPDATE"`
	Priority    *string   `json:"priority,omitempty" validate:"omitempty,oneof=LOW MEDIUM HIGH CRITICAL"`
	IsActive    *bool     `json:"isActive,omitempty"`
	Attachments []string  `json:"attachments,omitempty"`
}

func (r UpdateNoticeRequest) ToDomainCommand() (notice.UpdateNoticeCommand, error) {
	id, err := uuid.Parse(r.ID)
	if err != nil {
		return notice.UpdateNoticeCommand{}, err
	}

	cmd := notice.UpdateNoticeCommand{
		ID:          id,
		Title:       r.Title,
		Content:     r.Content,
		IsActive:    r.IsActive,
		Attachments: r.Attachments,
	}

	if r.Category != nil {
		category := notice.Category(*r.Category)
		cmd.Category = &category
	}

	if r.Priority != nil {
		priority := notice.Priority(*r.Priority)
		cmd.Priority = &priority
	}

	return cmd, nil
}

type NoticeResponse struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Category    string    `json:"category"`
	Priority    string    `json:"priority"`
	IsActive    bool      `json:"isActive"`
	PublishedAt *string   `json:"publishedAt"`
	CreatedAt   string    `json:"createdAt"`
	UpdatedAt   string    `json:"updatedAt"`
	PublishedBy string    `json:"publishedBy"`
	Attachments []string  `json:"attachments"`
}

func NoticeToResponse(n *notice.Notice) NoticeResponse {
	var publishedAt *string
	if n.PublishedAt() != nil {
		formatted := n.PublishedAt().Format(time.RFC3339)
		publishedAt = &formatted
	}

	return NoticeResponse{
		ID:          n.ID().String(),
		Title:       n.Title(),
		Content:     n.Content(),
		Category:    n.Category().String(),
		Priority:    n.Priority().String(),
		IsActive:    n.IsActive(),
		PublishedAt: publishedAt,
		CreatedAt:   n.CreatedAt().Format(time.RFC3339),
		UpdatedAt:   n.UpdatedAt().Format(time.RFC3339),
		PublishedBy: n.PublishedBy(),
		Attachments: n.Attachments(),
	}
}

func NoticesToResponse(notices []*notice.Notice) []NoticeResponse {
	responses := make([]NoticeResponse, len(notices))
	for i, n := range notices {
		responses[i] = NoticeToResponse(n)
	}
	return responses
}

type NoticeFilter struct {
	Category    *string `json:"category,omitempty" validate:"omitempty,oneof=GENERAL URGENT PUBLIC_NOTICE TENDER RECRUITMENT EVENT POLICY SERVICE_UPDATE"`
	Priority    *string `json:"priority,omitempty" validate:"omitempty,oneof=LOW MEDIUM HIGH CRITICAL"`
	IsActive    *bool   `json:"isActive,omitempty"`
	PublishedBy *string `json:"publishedBy,omitempty"`
	Limit       int32   `json:"limit,omitempty" validate:"omitempty,min=1,max=100"`
	Offset      int32   `json:"offset,omitempty" validate:"omitempty,min=0"`
}

func (f NoticeFilter) ToDomainFilter() notice.Filter {
	filter := notice.Filter{
		IsActive:    f.IsActive,
		PublishedBy: f.PublishedBy,
	}

	if f.Category != nil {
		category := notice.Category(*f.Category)
		filter.Category = &category
	}

	if f.Priority != nil {
		priority := notice.Priority(*f.Priority)
		filter.Priority = &priority
	}

	return filter
}

type PaginatedNoticesResponse struct {
	Notices []NoticeResponse `json:"notices"`
	Total   int64            `json:"total"`
	Limit   int32            `json:"limit"`
	Offset  int32            `json:"offset"`
}