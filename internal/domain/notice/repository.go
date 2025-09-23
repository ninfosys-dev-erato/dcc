package notice

import (
	"context"

	"github.com/google/uuid"
)

type Filter struct {
	Category    *Category
	Priority    *Priority
	IsActive    *bool
	PublishedBy *string
}

type Repository interface {
	Save(ctx context.Context, notice *Notice) error
	FindByID(ctx context.Context, id uuid.UUID) (*Notice, error)
	FindAll(ctx context.Context, filter Filter, limit, offset int32) ([]*Notice, error)
	FindActive(ctx context.Context) ([]*Notice, error)
	FindByCategory(ctx context.Context, category Category) ([]*Notice, error)
	FindUrgent(ctx context.Context) ([]*Notice, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Count(ctx context.Context, filter Filter) (int64, error)
}