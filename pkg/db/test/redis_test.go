package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockCache struct {
	mock.Mock
}

func (m *MockCache) Set(ctx context.Context, key, val string, exp time.Duration) error {
	return m.Called(ctx, key, val, exp).Error(0)
}
func (m *MockCache) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}
func (m *MockCache) DeleteByPrefix(ctx context.Context, prefix string) error {
	return m.Called(ctx, prefix).Error(0)
}

func TestCacheInterface(t *testing.T) {
	c := new(MockCache)
	ctx := context.Background()
	c.On("Set", ctx, "k", "v", time.Minute).Return(nil)

	err := c.Set(ctx, "k", "v", time.Minute)
	assert.NoError(t, err)
}
