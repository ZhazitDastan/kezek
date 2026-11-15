package catalog

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

const defaultTimezone = "Asia/Almaty"
const maxNameLen = 100
const maxSlugLen = 50

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) CreateBusiness(ctx context.Context, userID int64, input CreateBusinessInput) (Business, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.ToLower(strings.TrimSpace(input.Slug))
	input.Timezone = strings.TrimSpace(input.Timezone)

	if input.Name == "" || utf8.RuneCountInString(input.Name) > maxNameLen {
		return Business{}, ErrInvalidName
	}

	if utf8.RuneCountInString(input.Slug) > maxSlugLen {
		return Business{}, ErrInvalidSlug
	}
	if !slugRe.MatchString(input.Slug) {
		return Business{}, ErrInvalidSlug
	}

	if input.Timezone == "" {
		input.Timezone = defaultTimezone
	}
	if input.Timezone == "Local" {
		return Business{}, ErrInvalidTimezone
	}
	if _, err := time.LoadLocation(input.Timezone); err != nil {
		return Business{}, ErrInvalidTimezone
	}
	return s.store.CreateBusinessWithOwner(ctx, input, userID)
}

func (s *Service) ListMyBusinesses(ctx context.Context, userID int64) ([]Business, error) {
	return s.store.ListBusinessesByUser(ctx, userID)
}
