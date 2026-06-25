package service_test

import (
	"context"
	"taskmanager/pkg/db"
	"taskmanager/pkg/service"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockAuthRepo struct {
	mock.Mock
	db.AuthRepository
}

func (m *MockAuthRepo) GetUserByEmail(ctx context.Context, email string) (*db.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*db.User), args.Error(1)
}

func (m *MockAuthRepo) CreateUser(ctx context.Context, email, passwordHash string) (int64, error) {
	args := m.Called(ctx, email, passwordHash)
	return args.Get(0).(int64), args.Error(1)
}

func TestAuthService_Register(t *testing.T) {
	repo := new(MockAuthRepo)
	svc := service.NewAuthService(repo, "test-secret")

	repo.On("GetUserByEmail", mock.Anything, "new@example.com").Return(nil, db.ErrUserNotFound)
	repo.On("CreateUser", mock.Anything, "new@example.com", mock.AnythingOfType("string")).Return(int64(1), nil)

	req := service.UserRegisterRequest{Email: "new@example.com", Password: "123"}
	id, err := svc.Register(context.Background(), req)

	assert.NoError(t, err)
	assert.Equal(t, int64(1), id)
}

func TestAuthService_Login(t *testing.T) {
	repo := new(MockAuthRepo)
	svc := service.NewAuthService(repo, "test-secret")

	repo.On("GetUserByEmail", mock.Anything, "wrong@example.com").Return(nil, db.ErrUserNotFound)

	req := service.UserLoginRequest{Email: "wrong@example.com", Password: "123"}
	_, err := svc.Login(context.Background(), req)

	assert.ErrorIs(t, err, service.ErrInvalidCredentials)
}
