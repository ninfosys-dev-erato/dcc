package notice

import (
	"context"
	"git.ninjainfosys.com/dcc/internal/dto"
)

type Handler interface {
	CreateNotice(ctx context.Context, input dto.NewNotice) (*dto.Notice, error)
	UpdateNotice(ctx context.Context, input dto.UpdateNotice) (*dto.Notice, error)
	DeleteNotice(ctx context.Context, id string) (bool, error)
	ToggleNoticeStatus(ctx context.Context, id string) (*dto.Notice, error)
	Notices(ctx context.Context, filter *dto.NoticeFilter, limit *int32, offset *int32) ([]*dto.Notice, error)
	Notice(ctx context.Context, id string) (*dto.Notice, error)
	ActiveNotices(ctx context.Context) ([]*dto.Notice, error)
	NoticesByCategory(ctx context.Context, category dto.NoticeCategory) ([]*dto.Notice, error)
	UrgentNotices(ctx context.Context) ([]*dto.Notice, error)
}

type Usecase interface {
	CreateNotice(ctx context.Context, input dto.NewNotice) (*dto.Notice, error)
	UpdateNotice(ctx context.Context, input dto.UpdateNotice) (*dto.Notice, error)
	DeleteNotice(ctx context.Context, id string) (bool, error)
	ToggleNoticeStatus(ctx context.Context, id string) (*dto.Notice, error)
	Notices(ctx context.Context, filter *dto.NoticeFilter, limit *int32, offset *int32) ([]*dto.Notice, error)
	Notice(ctx context.Context, id string) (*dto.Notice, error)
	ActiveNotices(ctx context.Context) ([]*dto.Notice, error)
	NoticesByCategory(ctx context.Context, category dto.NoticeCategory) ([]*dto.Notice, error)
	UrgentNotices(ctx context.Context) ([]*dto.Notice, error)
}

type Repository interface {
	CreateNotice(ctx context.Context, input dto.NewNotice) (*dto.Notice, error)
	UpdateNotice(ctx context.Context, input dto.UpdateNotice) (*dto.Notice, error)
	DeleteNotice(ctx context.Context, id string) (bool, error)
	ToggleNoticeStatus(ctx context.Context, id string) (*dto.Notice, error)
	GetNotices(ctx context.Context, filter *dto.NoticeFilter, limit *int32, offset *int32) ([]*dto.Notice, error)
	GetNotice(ctx context.Context, id string) (*dto.Notice, error)
	GetActiveNotices(ctx context.Context) ([]*dto.Notice, error)
	GetNoticesByCategory(ctx context.Context, category dto.NoticeCategory) ([]*dto.Notice, error)
	GetUrgentNotices(ctx context.Context) ([]*dto.Notice, error)
}