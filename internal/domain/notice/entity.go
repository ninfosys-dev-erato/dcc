package notice

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNoticeNotFound     = errors.New("notice not found")
	ErrInvalidNoticeID    = errors.New("invalid notice ID")
	ErrInvalidNoticeData  = errors.New("invalid notice data")
	ErrNoticeAlreadyExists = errors.New("notice already exists")
)

type Notice struct {
	id          uuid.UUID
	title       string
	content     string
	category    Category
	priority    Priority
	isActive    bool
	publishedAt *time.Time
	createdAt   time.Time
	updatedAt   time.Time
	publishedBy string
	attachments []string
}

type Category string

const (
	CategoryGeneral       Category = "GENERAL"
	CategoryUrgent        Category = "URGENT"
	CategoryPublicNotice  Category = "PUBLIC_NOTICE"
	CategoryTender        Category = "TENDER"
	CategoryRecruitment   Category = "RECRUITMENT"
	CategoryEvent         Category = "EVENT"
	CategoryPolicy        Category = "POLICY"
	CategoryServiceUpdate Category = "SERVICE_UPDATE"
)

func (c Category) String() string {
	return string(c)
}

func (c Category) IsValid() bool {
	switch c {
	case CategoryGeneral, CategoryUrgent, CategoryPublicNotice, CategoryTender,
		CategoryRecruitment, CategoryEvent, CategoryPolicy, CategoryServiceUpdate:
		return true
	}
	return false
}

type Priority string

const (
	PriorityLow      Priority = "LOW"
	PriorityMedium   Priority = "MEDIUM"
	PriorityHigh     Priority = "HIGH"
	PriorityCritical Priority = "CRITICAL"
)

func (p Priority) String() string {
	return string(p)
}

func (p Priority) IsValid() bool {
	switch p {
	case PriorityLow, PriorityMedium, PriorityHigh, PriorityCritical:
		return true
	}
	return false
}

type CreateNoticeCommand struct {
	Title       string
	Content     string
	Category    Category
	Priority    Priority
	PublishedBy string
	Attachments []string
}

func (cmd CreateNoticeCommand) Validate() error {
	if cmd.Title == "" {
		return errors.New("title is required")
	}
	if cmd.Content == "" {
		return errors.New("content is required")
	}
	if !cmd.Category.IsValid() {
		return errors.New("invalid category")
	}
	if !cmd.Priority.IsValid() {
		return errors.New("invalid priority")
	}
	if cmd.PublishedBy == "" {
		return errors.New("publishedBy is required")
	}
	return nil
}

type UpdateNoticeCommand struct {
	ID          uuid.UUID
	Title       *string
	Content     *string
	Category    *Category
	Priority    *Priority
	IsActive    *bool
	Attachments []string
}

func (cmd UpdateNoticeCommand) Validate() error {
	if cmd.ID == uuid.Nil {
		return ErrInvalidNoticeID
	}
	if cmd.Category != nil && !cmd.Category.IsValid() {
		return errors.New("invalid category")
	}
	if cmd.Priority != nil && !cmd.Priority.IsValid() {
		return errors.New("invalid priority")
	}
	return nil
}

func NewNotice(cmd CreateNoticeCommand) (*Notice, error) {
	if err := cmd.Validate(); err != nil {
		return nil, err
	}

	now := time.Now()
	return &Notice{
		id:          uuid.New(),
		title:       cmd.Title,
		content:     cmd.Content,
		category:    cmd.Category,
		priority:    cmd.Priority,
		isActive:    true,
		publishedAt: &now,
		createdAt:   now,
		updatedAt:   now,
		publishedBy: cmd.PublishedBy,
		attachments: cmd.Attachments,
	}, nil
}

func (n *Notice) ID() uuid.UUID {
	return n.id
}

func (n *Notice) Title() string {
	return n.title
}

func (n *Notice) Content() string {
	return n.content
}

func (n *Notice) Category() Category {
	return n.category
}

func (n *Notice) Priority() Priority {
	return n.priority
}

func (n *Notice) IsActive() bool {
	return n.isActive
}

func (n *Notice) PublishedAt() *time.Time {
	return n.publishedAt
}

func (n *Notice) CreatedAt() time.Time {
	return n.createdAt
}

func (n *Notice) UpdatedAt() time.Time {
	return n.updatedAt
}

func (n *Notice) PublishedBy() string {
	return n.publishedBy
}

func (n *Notice) Attachments() []string {
	return n.attachments
}

func (n *Notice) Update(cmd UpdateNoticeCommand) error {
	if err := cmd.Validate(); err != nil {
		return err
	}

	if cmd.Title != nil {
		n.title = *cmd.Title
	}
	if cmd.Content != nil {
		n.content = *cmd.Content
	}
	if cmd.Category != nil {
		n.category = *cmd.Category
	}
	if cmd.Priority != nil {
		n.priority = *cmd.Priority
	}
	if cmd.IsActive != nil {
		n.isActive = *cmd.IsActive
	}
	if cmd.Attachments != nil {
		n.attachments = cmd.Attachments
	}

	n.updatedAt = time.Now()
	return nil
}

func (n *Notice) Activate() {
	n.isActive = true
	n.updatedAt = time.Now()
}

func (n *Notice) Deactivate() {
	n.isActive = false
	n.updatedAt = time.Now()
}

func (n *Notice) ToggleStatus() {
	n.isActive = !n.isActive
	n.updatedAt = time.Now()
}

func (n *Notice) IsUrgent() bool {
	return n.priority == PriorityCritical || n.category == CategoryUrgent
}