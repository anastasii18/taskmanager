package db_test

import (
	"context"
	"taskmanager/pkg/db"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
)

func TestTaskRepository_Integration(t *testing.T) {
	ctx := context.Background()

	// 1. Поднимаем MySQL контейнер
	mysqlContainer, err := mysql.RunContainer(ctx,
		testcontainers.WithImage("mysql:8.0"),
		mysql.WithDatabase("testdb"),
		mysql.WithUsername("root"),
		mysql.WithPassword("secret"),
	)
	require.NoError(t, err)

	// Контейнер будет удален автоматически после завершения теста
	defer func() {
		if err := mysqlContainer.Terminate(ctx); err != nil {
			t.Fatalf("failed to terminate container: %s", err)
		}
	}()

	// 2. Подключаемся к БД
	connStr, err := mysqlContainer.ConnectionString(ctx, "parseTime=true")
	require.NoError(t, err)

	dbConn, err := db.NewMySQLDB(connStr)
	require.NoError(t, err)

	// 3. Запускаем миграции
	err = db.Migrate(dbConn.DB, "../migrations")
	require.NoError(t, err)

	// Инициализируем репозиторий
	repo := db.NewRepository(dbConn)

	userID, err := repo.CreateUser(ctx, "test@example.com", "hash")
	require.NoError(t, err)

	teamID, err := repo.CreateTeamWithOwner(ctx, "Test Team", userID)
	require.NoError(t, err)

	t.Run("CreateTask and GetTasks", func(t *testing.T) {
		taskID, err := repo.CreateTask(ctx, teamID, userID, "Integration Task", "Description")
		assert.NoError(t, err)
		assert.True(t, taskID > 0)

		// Проверяем фильтрацию
		statusTodo := "todo"
		tasks, err := repo.GetTasks(ctx, db.TaskFilter{
			TeamID: &teamID,
			Status: &statusTodo,
			Limit:  10,
		})

		assert.NoError(t, err)
		assert.Len(t, tasks, 1)

		assert.Equal(t, "Integration Task", tasks[0].Title)
		assert.Equal(t, "todo", tasks[0].Status)
	})

	t.Run("UpdateTaskWithHistory", func(t *testing.T) {
		taskID, _ := repo.CreateTask(ctx, teamID, userID, "Task To Update", "")

		updates := map[string]interface{}{
			"status": "done",
		}
		err := repo.UpdateTaskWithHistory(ctx, taskID, userID, updates)
		assert.NoError(t, err)

		history, err := repo.GetTaskHistory(ctx, taskID)
		assert.NoError(t, err)
		assert.Len(t, history, 1)

		assert.Equal(t, "status", history[0].FieldName)
		assert.Equal(t, "todo", *history[0].OldValue) // Дефолтное значение
		assert.Equal(t, "done", *history[0].NewValue)
		assert.Equal(t, userID, history[0].ChangedBy)

		_, _ = repo.GetMemberRole(ctx, teamID, userID)
		_ = repo.AddTeamMember(ctx, teamID, userID, "admin")
		teams, _ := repo.GetTeamsByUserID(ctx, userID)
		assert.NotEmpty(t, teams)
	})

	t.Run("Complex SQL Queries", func(t *testing.T) {
		ctx := context.Background()

		taskID, err := repo.CreateTask(ctx, teamID, userID, "Complex Task", "Desc")
		assert.NoError(t, err)

		// Переводим эту задачу в статус 'done', чтобы она попала в статистику
		updates := map[string]interface{}{"status": "done"}
		err = repo.UpdateTaskWithHistory(ctx, taskID, userID, updates)
		assert.NoError(t, err)

		// Тест GetTeamsStats
		stats, err := repo.GetTeamsStats(ctx)
		assert.NoError(t, err)
		assert.NotEmpty(t, stats)

		assert.Equal(t, "Test Team", stats[0].TeamName)
		assert.True(t, stats[0].Participants >= 1)
		assert.True(t, stats[0].DoneTasks >= 1)

		// Тест GetTopUsersPerTeam
		topUsers, err := repo.GetTopUsersPerTeam(ctx)
		assert.NoError(t, err)
		assert.NotEmpty(t, topUsers)

		assert.Equal(t, teamID, topUsers[0]["team_id"])
		assert.Equal(t, userID, topUsers[0]["created_by"])

		// Тест GetInvalidTasks

		strangerID, err := repo.CreateUser(ctx, "stranger@example.com", "hash")
		assert.NoError(t, err)

		invalidTaskID, _ := repo.CreateTask(ctx, teamID, userID, "Invalid Task", "")

		// Назначаем задачу на strangerID. Он существует в БД, но не состоит в нашей команде
		err = repo.UpdateTaskWithHistory(ctx, invalidTaskID, userID, map[string]interface{}{"assignee_id": strangerID})
		assert.NoError(t, err)

		invalidTasks, err := repo.GetInvalidTasks(ctx)
		assert.NoError(t, err)
		assert.NotEmpty(t, invalidTasks, "Список невалидных задач не должен быть пустым")

		found := false
		for _, it := range invalidTasks {
			if it["id"] == invalidTaskID {
				found = true
				break
			}
		}
		assert.True(t, found, "Невалидная задача не найдена запросом")
	})

	t.Run("Remaining Task Repo Methods", func(t *testing.T) {
		ctx := context.Background()

		taskID, err := repo.CreateTask(ctx, teamID, userID, "Complex Task", "Desc")
		assert.NoError(t, err)

		tid, err := repo.GetTaskTeamID(ctx, taskID)
		assert.NoError(t, err)
		assert.Equal(t, teamID, tid)

		history, err := repo.GetTaskHistory(ctx, taskID)
		assert.NoError(t, err)
		assert.NotNil(t, history)
	})
}
