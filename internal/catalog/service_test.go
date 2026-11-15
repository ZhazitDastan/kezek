package catalog

import (
	"context"
	"time"
)

type fakeStore struct {
	called     bool
	gotInput   CreateBusinessInput
	gotOwnerID int64
	createErr  error
}

var _ Store = (*fakeStore)(nil)

func (f *fakeStore) CreateBusinessWithOwner(ctx context.Context, input CreateBusinessInput, ownerID int64) (Business, error) {
	f.gotInput = input
	f.gotOwnerID = ownerID
	f.called = true
	if f.createErr != nil {
		return Business{}, f.createErr
	}
	return Business{ID: 1, Name: input.Name, Slug: input.Slug, Timezone: input.Timezone, CreatedAt: time.Now()}, nil
}

func (f *fakeStore) ListBusinessesByUser(ctx context.Context, userID int64) ([]Business, error) {
	return nil, nil
}

func (f *fakeStore) GetMemberRole(ctx context.Context, businessID, userID int64) (Role, error) {
	return "", nil
}
