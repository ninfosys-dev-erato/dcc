package graphql

import (
	"context"

	noticeApp "git.ninjainfosys.com/dcc/internal/application/notice"
	"git.ninjainfosys.com/dcc/internal/dto"
	"git.ninjainfosys.com/dcc/internal/modules/notice"
)

type NoticeAdapter struct {
	appService *noticeApp.ApplicationService
}

func NewNoticeAdapter(appService *noticeApp.ApplicationService) notice.Usecase {
	return &NoticeAdapter{
		appService: appService,
	}
}

func (a *NoticeAdapter) CreateNotice(ctx context.Context, input dto.NewNotice) (*dto.Notice, error) {
	req := noticeApp.CreateNoticeRequest{
		Title:       input.Title,
		Content:     input.Content,
		Category:    input.Category.String(),
		Priority:    input.Priority.String(),
		PublishedBy: input.PublishedBy,
		Attachments: input.Attachments,
	}

	resp, err := a.appService.CreateNotice(ctx, req)
	if err != nil {
		return nil, err
	}

	return a.appResponseToDTO(*resp), nil
}

func (a *NoticeAdapter) UpdateNotice(ctx context.Context, input dto.UpdateNotice) (*dto.Notice, error) {
	req := noticeApp.UpdateNoticeRequest{
		ID:          input.ID,
		Attachments: input.Attachments,
	}

	if input.Title != nil {
		req.Title = input.Title
	}
	if input.Content != nil {
		req.Content = input.Content
	}
	if input.Category != nil {
		category := input.Category.String()
		req.Category = &category
	}
	if input.Priority != nil {
		priority := input.Priority.String()
		req.Priority = &priority
	}
	if input.IsActive != nil {
		req.IsActive = input.IsActive
	}

	resp, err := a.appService.UpdateNotice(ctx, req)
	if err != nil {
		return nil, err
	}

	return a.appResponseToDTO(*resp), nil
}

func (a *NoticeAdapter) DeleteNotice(ctx context.Context, id string) (bool, error) {
	err := a.appService.DeleteNotice(ctx, id)
	return err == nil, err
}

func (a *NoticeAdapter) ToggleNoticeStatus(ctx context.Context, id string) (*dto.Notice, error) {
	resp, err := a.appService.ToggleNoticeStatus(ctx, id)
	if err != nil {
		return nil, err
	}

	return a.appResponseToDTO(*resp), nil
}

func (a *NoticeAdapter) Notices(ctx context.Context, filter *dto.NoticeFilter, limit *int32, offset *int32) ([]*dto.Notice, error) {
	req := noticeApp.NoticeFilter{}

	if filter != nil {
		if filter.Category != nil {
			category := filter.Category.String()
			req.Category = &category
		}
		if filter.Priority != nil {
			priority := filter.Priority.String()
			req.Priority = &priority
		}
		req.IsActive = filter.IsActive
		req.PublishedBy = filter.PublishedBy
	}

	if limit != nil {
		req.Limit = *limit
	}
	if offset != nil {
		req.Offset = *offset
	}

	resp, err := a.appService.GetNotices(ctx, req)
	if err != nil {
		return nil, err
	}

	return a.appResponseSliceToDTO(resp.Notices), nil
}

func (a *NoticeAdapter) Notice(ctx context.Context, id string) (*dto.Notice, error) {
	resp, err := a.appService.GetNotice(ctx, id)
	if err != nil {
		return nil, err
	}

	return a.appResponseToDTO(*resp), nil
}

func (a *NoticeAdapter) ActiveNotices(ctx context.Context) ([]*dto.Notice, error) {
	resp, err := a.appService.GetActiveNotices(ctx)
	if err != nil {
		return nil, err
	}

	return a.appResponseSliceToDTO(resp), nil
}

func (a *NoticeAdapter) NoticesByCategory(ctx context.Context, category dto.NoticeCategory) ([]*dto.Notice, error) {
	resp, err := a.appService.GetNoticesByCategory(ctx, category.String())
	if err != nil {
		return nil, err
	}

	return a.appResponseSliceToDTO(resp), nil
}

func (a *NoticeAdapter) UrgentNotices(ctx context.Context) ([]*dto.Notice, error) {
	resp, err := a.appService.GetUrgentNotices(ctx)
	if err != nil {
		return nil, err
	}

	return a.appResponseSliceToDTO(resp), nil
}

func (a *NoticeAdapter) appResponseToDTO(resp noticeApp.NoticeResponse) *dto.Notice {
	var category dto.NoticeCategory
	category.UnmarshalGQL(resp.Category)

	var priority dto.NoticePriority
	priority.UnmarshalGQL(resp.Priority)

	return &dto.Notice{
		ID:          resp.ID,
		Title:       resp.Title,
		Content:     resp.Content,
		Category:    category,
		Priority:    priority,
		IsActive:    resp.IsActive,
		PublishedAt: *resp.PublishedAt,
		CreatedAt:   resp.CreatedAt,
		UpdatedAt:   resp.UpdatedAt,
		PublishedBy: resp.PublishedBy,
		Attachments: resp.Attachments,
	}
}

func (a *NoticeAdapter) appResponseSliceToDTO(resp []noticeApp.NoticeResponse) []*dto.Notice {
	dtos := make([]*dto.Notice, len(resp))
	for i, r := range resp {
		dtos[i] = a.appResponseToDTO(r)
	}
	return dtos
}