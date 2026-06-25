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

type MockTaskRepo struct {
	mock.Mock
	db.TaskRepository
}

func (m *MockTaskRepo) CreateTask(ctx context.Context, teamID, createdBy int64, title, desc string) (int64, error) {
	args := m.Called(ctx, teamID, createdBy, title, desc)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskRepo) GetTasks(ctx context.Context, filter db.TaskFilter) ([]db.TaskRow, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]db.TaskRow), args.Error(1)
}

func (m *MockTaskRepo) UpdateTaskWithHistory(ctx context.Context, taskID, changedBy int64, updates map[string]interface{}) error {
	args := m.Called(ctx, taskID, changedBy, updates)
	return args.Error(0)
}

func (m *MockTaskRepo) GetTaskTeamID(ctx context.Context, taskID int64) (int64, error) {
	args := m.Called(ctx, taskID)
	return args.Get(0).(int64), args.Error(1)
}

type MockTeamRepo struct {
	mock.Mock
	db.TeamRepository
}

func (m *MockTeamRepo) GetMemberRole(ctx context.Context, teamID, userID int64) (string, error) {
	args := m.Called(ctx, teamID, userID)
	return args.String(0), args.Error(1)
}

type MockCache struct {
	mock.Mock
}

func (m *MockCache) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func (m *MockCache) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
	args := m.Called(ctx, key, value, expiration)
	return args.Error(0)
}

func (m *MockCache) DeleteByPrefix(ctx context.Context, prefix string) error {
	args := m.Called(ctx, prefix)
	return args.Error(0)
}

func (m *MockCache) Close() error {
	args := m.Called()
	return args.Error(0)
}

func TestTaskService_CreateTask(t *testing.T) {
	taskRepo := new(MockTaskRepo)
	teamRepo := new(MockTeamRepo)
	cache := new(MockCache)

	teamRepo.On("GetMemberRole", mock.Anything, int64(1), int64(10)).Return("member", nil)
	taskRepo.On("CreateTask", mock.Anything, int64(1), int64(10), "Title", "Desc").Return(int64(99), nil)
	cache.On("DeleteByPrefix", mock.Anything, "team:1:tasks:").Return(nil) // Ожидаем инвалидацию кэша

	svc := service.NewTaskService(taskRepo, teamRepo, cache)
	req := service.CreateTaskRequest{TeamID: 1, Title: "Title", Description: "Desc"}

	id, err := svc.CreateTask(context.Background(), 10, req)

	assert.NoError(t, err)
	assert.Equal(t, int64(99), id)
}

func TestTaskService_GetTasks(t *testing.T) {
	taskRepo := new(MockTaskRepo)
	teamRepo := new(MockTeamRepo)
	cache := new(MockCache)

	teamID := int64(1)
	filter := db.TaskFilter{TeamID: &teamID, Limit: 10, Offset: 0}

	cache.On("Get", mock.Anything, "team:1:tasks:limit:10:offset:0").Return("", assert.AnError)

	fakeTasks := []db.TaskRow{{ID: int64(1), Title: "DB Task"}}
	taskRepo.On("GetTasks", mock.Anything, filter).Return(fakeTasks, nil)

	cache.On("Set", mock.Anything, "team:1:tasks:limit:10:offset:0", mock.AnythingOfType("string"), 5*time.Minute).Return(nil)

	svc := service.NewTaskService(taskRepo, teamRepo, cache)

	tasks, err := svc.GetTasks(context.Background(), filter)

	assert.NoError(t, err)
	assert.Len(t, tasks, 1)
	assert.Equal(t, "DB Task", tasks[0].Title)
}

func TestTaskService_UpdateTask(t *testing.T) {
	taskRepo := new(MockTaskRepo)
	teamRepo := new(MockTeamRepo)
	cache := new(MockCache)

	status := "in_progress"
	req := service.UpdateTaskRequest{Status: &status}

	taskRepo.On("GetTaskTeamID", mock.Anything, int64(1)).Return(int64(5), nil)

	teamRepo.On("GetMemberRole", mock.Anything, int64(5), int64(10)).Return("member", nil)

	taskRepo.On("UpdateTaskWithHistory", mock.Anything, int64(1), int64(10), map[string]interface{}{"status": "in_progress"}).Return(nil)

	cache.On("DeleteByPrefix", mock.Anything, "team:5:tasks:").Return(nil)

	svc := service.NewTaskService(taskRepo, teamRepo, cache)
	err := svc.UpdateTask(context.Background(), 1, 10, req)

	assert.NoError(t, err)
}
