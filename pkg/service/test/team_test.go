package service_test

import (
	"context"
	"taskmanager/pkg/db"
	"taskmanager/pkg/service"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockEmailService struct {
	mock.Mock
	service.EmailService
}

func (m *MockEmailService) SendInvite(email string, teamName string) error {
	args := m.Called(email, teamName)
	return args.Error(0)
}

func (m *MockTeamRepo) CreateTeamWithOwner(ctx context.Context, name string, userID int64) (int64, error) {
	args := m.Called(ctx, name, userID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTeamRepo) GetTeamsByUserID(ctx context.Context, userID int64) ([]db.UserTeamRow, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]db.UserTeamRow), args.Error(1)
}

func (m *MockTeamRepo) AddTeamMember(ctx context.Context, teamID, userID int64, role string) error {
	args := m.Called(ctx, teamID, userID, role)
	return args.Error(0)
}

func TestTeamService_CreateTeam(t *testing.T) {
	teamRepo := new(MockTeamRepo)
	authRepo := new(MockAuthRepo)
	emailService := new(MockEmailService)
	svc := service.NewTeamService(teamRepo, authRepo, emailService)

	teamRepo.On("CreateTeamWithOwner", mock.Anything, "Backend Team", int64(10)).Return(int64(5), nil)

	id, err := svc.CreateTeam(context.Background(), 10, service.CreateTeamRequest{Name: "Backend Team"})

	assert.NoError(t, err)
	assert.Equal(t, int64(5), id)
}

func TestTeamService_GetTeams(t *testing.T) {
	teamRepo := new(MockTeamRepo)
	authRepo := new(MockAuthRepo)
	emailService := new(MockEmailService)
	svc := service.NewTeamService(teamRepo, authRepo, emailService)

	mockRows := []db.UserTeamRow{
		{TeamID: 1, Name: "A", Role: "owner", CreatedAt: time.Now()},
	}
	teamRepo.On("GetTeamsByUserID", mock.Anything, int64(10)).Return(mockRows, nil)

	teams, err := svc.GetTeams(context.Background(), 10)

	assert.NoError(t, err)
	assert.Len(t, teams, 1)
	assert.Equal(t, "A", teams[0].Name)
}

func TestTeamService_InviteUser(t *testing.T) {
	teamRepo := new(MockTeamRepo)
	authRepo := new(MockAuthRepo)
	emailService := new(MockEmailService)
	svc := service.NewTeamService(teamRepo, authRepo, emailService)

	emailService.On("SendInvite", "bob@test.com", mock.Anything).Return(nil)

	teamRepo.On("GetMemberRole", mock.Anything, int64(1), int64(10)).Return("admin", nil)
	authRepo.On("GetUserByEmail", mock.Anything, "bob@test.com").Return(&db.User{ID: 2}, nil)
	teamRepo.On("AddTeamMember", mock.Anything, int64(1), int64(2), "member").Return(nil)

	err := svc.InviteUser(context.Background(), 1, 10, service.InviteUserRequest{Email: "bob@test.com", Role: "member"})

	assert.NoError(t, err)
	emailService.AssertExpectations(t)
}
