package graphql

import (
	"context"

	"git.ninjainfosys.com/dcc/internal/dto"
	"git.ninjainfosys.com/dcc/internal/modules/notice"
)

type handler struct {
	ctx     context.Context
	usecase notice.Usecase
}

func NewHandler(ctx context.Context, usecase notice.Usecase) notice.Handler {
	return &handler{
		ctx:     ctx,
		usecase: usecase,
	}
}

func (h *handler) CreateNotice(ctx context.Context, input dto.NewNotice) (*dto.Notice, error) {
	return h.usecase.CreateNotice(ctx, input)
}

func (h *handler) UpdateNotice(ctx context.Context, input dto.UpdateNotice) (*dto.Notice, error) {
	return h.usecase.UpdateNotice(ctx, input)
}

func (h *handler) DeleteNotice(ctx context.Context, id string) (bool, error) {
	return h.usecase.DeleteNotice(ctx, id)
}

func (h *handler) ToggleNoticeStatus(ctx context.Context, id string) (*dto.Notice, error) {
	return h.usecase.ToggleNoticeStatus(ctx, id)
}

func (h *handler) Notices(ctx context.Context, filter *dto.NoticeFilter, limit *int32, offset *int32) ([]*dto.Notice, error) {
	return h.usecase.Notices(ctx, filter, limit, offset)
}

func (h *handler) Notice(ctx context.Context, id string) (*dto.Notice, error) {
	return h.usecase.Notice(ctx, id)
}

func (h *handler) ActiveNotices(ctx context.Context) ([]*dto.Notice, error) {
	return h.usecase.ActiveNotices(ctx)
}

func (h *handler) NoticesByCategory(ctx context.Context, category dto.NoticeCategory) ([]*dto.Notice, error) {
	return h.usecase.NoticesByCategory(ctx, category)
}

func (h *handler) UrgentNotices(ctx context.Context) ([]*dto.Notice, error) {
	return h.usecase.UrgentNotices(ctx)
}