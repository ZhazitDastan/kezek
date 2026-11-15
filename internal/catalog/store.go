package catalog

import (
	"context"
	"errors"
	"time"
)

var (
	ErrSlugTaken       = errors.New("slug is already taken")
	ErrNotFound        = errors.New("business or member not found")
	ErrInvalidName     = errors.New("invalid business name")
	ErrInvalidSlug     = errors.New("invalid business slug")
	ErrInvalidTimezone = errors.New("invalid business timezone")
)

type Role string

const (
	RoleOwner Role = "owner"
	RoleAdmin Role = "admin"
	RoleStaff Role = "staff"
)

type Business struct {
	ID        int64
	Name      string
	Slug      string
	Timezone  string
	CreatedAt time.Time
}

type CreateBusinessInput struct {
	Name     string
	Slug     string
	Timezone string
}

type Store interface {
	CreateBusinessWithOwner(ctx context.Context, input CreateBusinessInput, ownerID int64) (Business, error)
	ListBusinessesByUser(ctx context.Context, userID int64) ([]Business, error)
	GetMemberRole(ctx context.Context, businessID, userID int64) (Role, error)
}
