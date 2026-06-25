-- +goose Up
-- Индексы для таблицы tasks
CREATE INDEX idx_tasks_filter ON tasks(team_id, status, assignee_id);
CREATE INDEX idx_tasks_stats ON tasks(team_id, status, updated_at);
CREATE INDEX idx_tasks_created_at ON tasks(created_at);

-- Индекс для таблицы task_history (быстрая выборка истории с сортировкой)
CREATE INDEX idx_task_history_task_date ON task_history(task_id, changed_at);

-- +goose Down
DROP INDEX idx_task_history_task_date ON task_history;
DROP INDEX idx_tasks_created_at ON tasks;
DROP INDEX idx_tasks_stats ON tasks;
DROP INDEX idx_tasks_filter ON tasks;
