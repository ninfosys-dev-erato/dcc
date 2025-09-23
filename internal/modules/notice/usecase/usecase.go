package usecase

import (
	"context"

	"git.ninjainfosys.com/dcc/internal/dto"
	"git.ninjainfosys.com/dcc/internal/modules/notice"
)

type usecase struct {
	repo notice.Repository
}

func NewUsecase(repo notice.Repository) notice.Usecase {
	return &usecase{
		repo: repo,
	}
}

func (u *usecase) CreateNotice(ctx context.Context, input dto.NewNotice) (*dto.Notice, error) {
	return u.repo.CreateNotice(ctx, input)
}

func (u *usecase) UpdateNotice(ctx context.Context, input dto.UpdateNotice) (*dto.Notice, error) {
	return u.repo.UpdateNotice(ctx, input)
}

func (u *usecase) DeleteNotice(ctx context.Context, id string) (bool, error) {
	return u.repo.DeleteNotice(ctx, id)
}

func (u *usecase) ToggleNoticeStatus(ctx context.Context, id string) (*dto.Notice, error) {
	return u.repo.ToggleNoticeStatus(ctx, id)
}

func (u *usecase) Notices(ctx context.Context, filter *dto.NoticeFilter, limit *int32, offset *int32) ([]*dto.Notice, error) {
	return u.repo.GetNotices(ctx, filter, limit, offset)
}

func (u *usecase) Notice(ctx context.Context, id string) (*dto.Notice, error) {
	return u.repo.GetNotice(ctx, id)
}

func (u *usecase) ActiveNotices(ctx context.Context) ([]*dto.Notice, error) {
	return u.repo.GetActiveNotices(ctx)
}

func (u *usecase) NoticesByCategory(ctx context.Context, category dto.NoticeCategory) ([]*dto.Notice, error) {
	return u.repo.GetNoticesByCategory(ctx, category)
}

func (u *usecase) UrgentNotices(ctx context.Context) ([]*dto.Notice, error) {
	return u.repo.GetUrgentNotices(ctx)
}