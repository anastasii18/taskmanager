package db

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
)

type TaskRepository interface {
	CreateTask(ctx context.Context, teamID, createdBy int64, title, desc string) (int64, error)
	UpdateTaskWithHistory(ctx context.Context, taskID, changedBy int64, updates map[string]interface{}) error
	GetTeamsStats(ctx context.Context) ([]TeamStats, error)
	GetTopUsersPerTeam(ctx context.Context) ([]map[string]interface{}, error)
	GetInvalidTasks(ctx context.Context) ([]map[string]interface{}, error)
	GetTasks(ctx context.Context, filter TaskFilter) ([]TaskRow, error)
	GetTaskHistory(ctx context.Context, taskID int64) ([]TaskHistoryRow, error)
	GetTaskTeamID(ctx context.Context, taskID int64) (int64, error)
}

var _ TaskRepository = (*Repository)(nil)

func (r *Repository) CreateTask(ctx context.Context, teamID, createdBy int64, title, desc string) (int64, error) {
	query, args, err := sq.Insert("tasks").
		Columns("team_id", "title", "description", "created_by").
		Values(teamID, title, desc, createdBy).
		PlaceholderFormat(sq.Question).ToSql()

	if err != nil {
		return 0, err
	}

	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) GetTasks(ctx context.Context, filter TaskFilter) ([]TaskRow, error) {
	b := sq.Select("id", "team_id", "title", "status", "assignee_id", "created_at").
		From("tasks").
		PlaceholderFormat(sq.Question)

	if filter.TeamID != nil {
		b = b.Where(sq.Eq{"team_id": *filter.TeamID})
	}
	if filter.Status != nil {
		b = b.Where(sq.Eq{"status": *filter.Status})
	}
	if filter.AssigneeID != nil {
		b = b.Where(sq.Eq{"assignee_id": *filter.AssigneeID})
	}

	// Пагинация на уровне БД
	if filter.Limit > 0 {
		b = b.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		b = b.Offset(filter.Offset)
	}

	query, args, err := b.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []TaskRow
	for rows.Next() {
		var t TaskRow
		if err := rows.Scan(&t.ID, &t.TeamID, &t.Title, &t.Status, &t.AssigneeID, &t.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	if tasks == nil {
		tasks = make([]TaskRow, 0)
	}
	return tasks, nil
}

func (r *Repository) UpdateTaskWithHistory(ctx context.Context, taskID, changedBy int64, updates map[string]interface{}) (err error) {
	if len(updates) == 0 {
		return nil
	}

	tx, beginErr := r.db.BeginTx(ctx, nil)
	if beginErr != nil {
		return fmt.Errorf("begin tx: %w", beginErr)
	}

	// Отложенный rollback/commit без риска shadowing переменной err
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	// Получаем текущие значения для аудита
	var oldStatus string
	var oldAssignee *int64
	q, a, _ := sq.Select("status", "assignee_id").From("tasks").Where(sq.Eq{"id": taskID}).PlaceholderFormat(sq.Question).ToSql()
	if scanErr := tx.QueryRowContext(ctx, q, a...).Scan(&oldStatus, &oldAssignee); scanErr != nil {
		err = fmt.Errorf("get old task: %w", scanErr)
		return
	}

	updateBuilder := sq.Update("tasks").Where(sq.Eq{"id": taskID}).PlaceholderFormat(sq.Question)
	for k, v := range updates {
		updateBuilder = updateBuilder.Set(k, v)
	}
	updQuery, updArgs, _ := updateBuilder.ToSql()

	if _, execErr := tx.ExecContext(ctx, updQuery, updArgs...); execErr != nil {
		err = fmt.Errorf("update task: %w", execErr)
		return
	}

	histBuilder := sq.Insert("task_history").Columns("task_id", "changed_by", "field_name", "old_value", "new_value").PlaceholderFormat(sq.Question)

	if newStatus, ok := updates["status"].(string); ok && newStatus != oldStatus {
		histBuilder = histBuilder.Values(taskID, changedBy, "status", oldStatus, newStatus)
	}
	if newAssignee, ok := updates["assignee_id"].(int64); ok {
		oldVal := "NULL"
		var oldAssigneeVal int64 = -1

		if oldAssignee != nil {
			oldVal = fmt.Sprintf("%d", *oldAssignee)
			oldAssigneeVal = *oldAssignee
		}

		if newAssignee != oldAssigneeVal {
			histBuilder = histBuilder.Values(taskID, changedBy, "assignee_id", oldVal, fmt.Sprintf("%d", newAssignee))
		}
	}

	histQuery, histArgs, _ := histBuilder.ToSql()
	if len(histArgs) > 0 {
		if _, histErr := tx.ExecContext(ctx, histQuery, histArgs...); histErr != nil {
			err = fmt.Errorf("insert history: %w", histErr)
			return
		}
	}

	return
}

func (r *Repository) GetTeamsStats(ctx context.Context) ([]TeamStats, error) {
	query, args, err := sq.Select(
		"t.name",
		"COUNT(DISTINCT tm.user_id) AS participants",
		"COUNT(DISTINCT tk.id) AS done_tasks",
	).
		From("teams t").
		LeftJoin("team_members tm ON t.id = tm.team_id").
		LeftJoin("tasks tk ON t.id = tk.team_id AND tk.status = 'done' AND tk.updated_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)").
		GroupBy("t.id").
		PlaceholderFormat(sq.Question).ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []TeamStats
	for rows.Next() {
		var s TeamStats
		if err := rows.Scan(&s.TeamName, &s.Participants, &s.DoneTasks); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, nil
}

func (r *Repository) GetTopUsersPerTeam(ctx context.Context) ([]map[string]interface{}, error) {
	// Squirrel не поддерживает CTE (WITH)
	cte := `WITH RankedTasks AS (
		SELECT team_id, created_by, COUNT(*) as task_count,
		ROW_NUMBER() OVER(PARTITION BY team_id ORDER BY COUNT(*) DESC) as rnk
		FROM tasks
		WHERE created_at >= DATE_SUB(NOW(), INTERVAL 1 MONTH)
		GROUP BY team_id, created_by
	)`

	query, args, err := sq.Select("team_id", "created_by", "task_count").
		From("RankedTasks").
		Where("rnk <= 3").
		Prefix(cte).
		PlaceholderFormat(sq.Question).ToSql()

	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query top users: %w", err)
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var teamID, createdBy, taskCount int64

		if err := rows.Scan(&teamID, &createdBy, &taskCount); err != nil {
			return nil, fmt.Errorf("scan top user row: %w", err)
		}

		result = append(result, map[string]interface{}{
			"team_id":    teamID,
			"created_by": createdBy,
			"task_count": taskCount,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	if result == nil {
		result = make([]map[string]interface{}, 0)
	}

	return result, nil
}

func (r *Repository) GetInvalidTasks(ctx context.Context) ([]map[string]interface{}, error) {
	query, args, err := sq.Select("t.id", "t.title", "t.assignee_id").
		From("tasks t").
		LeftJoin("team_members tm ON t.team_id = tm.team_id AND t.assignee_id = tm.user_id").
		Where("t.assignee_id IS NOT NULL").
		Where("tm.user_id IS NULL").
		PlaceholderFormat(sq.Question).ToSql()

	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query invalid tasks: %w", err)
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var id int64
		var title string
		var assigneeID *int64

		if err := rows.Scan(&id, &title, &assigneeID); err != nil {
			return nil, fmt.Errorf("scan invalid task row: %w", err)
		}

		result = append(result, map[string]interface{}{
			"id":          id,
			"title":       title,
			"assignee_id": assigneeID,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	if result == nil {
		result = make([]map[string]interface{}, 0)
	}

	return result, nil
}

func (r *Repository) GetTaskHistory(ctx context.Context, taskID int64) ([]TaskHistoryRow, error) {
	query, args, err := sq.Select("field_name", "old_value", "new_value", "changed_by", "changed_at").
		From("task_history").
		Where(sq.Eq{"task_id": taskID}).
		OrderBy("changed_at DESC").
		PlaceholderFormat(sq.Question).ToSql()

	if err != nil {
		return nil, fmt.Errorf("build history query: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query task history: %w", err)
	}
	defer rows.Close()

	var history []TaskHistoryRow
	for rows.Next() {
		var h TaskHistoryRow
		if err := rows.Scan(&h.FieldName, &h.OldValue, &h.NewValue, &h.ChangedBy, &h.ChangedAt); err != nil {
			return nil, fmt.Errorf("scan history row: %w", err)
		}
		history = append(history, h)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	if history == nil {
		history = make([]TaskHistoryRow, 0)
	}
	return history, nil
}

func (r *Repository) GetTaskTeamID(ctx context.Context, taskID int64) (int64, error) {
	var teamID int64
	query, args, err := sq.Select("team_id").
		From("tasks").
		Where(sq.Eq{"id": taskID}).
		PlaceholderFormat(sq.Question).ToSql()

	if err != nil {
		return 0, err
	}

	err = r.db.QueryRowContext(ctx, query, args...).Scan(&teamID)
	return teamID, err
}
