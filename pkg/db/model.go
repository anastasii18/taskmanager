package db

import "time"

type User struct {
	ID           int64     `db:"id"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
}

type Team struct {
	ID        int64     `db:"id"`
	Name      string    `db:"name"`
	CreatedBy int64     `db:"created_by"`
	CreatedAt time.Time `db:"created_at"`
}

type TeamMember struct {
	TeamID   int64     `db:"team_id"`
	UserID   int64     `db:"user_id"`
	Role     string    `db:"role"`
	JoinedAt time.Time `db:"joined_at"`
}

type UserTeamRow struct {
	TeamID    int64     `db:"id"`
	Name      string    `db:"name"`
	Role      string    `db:"role"`
	CreatedAt time.Time `db:"created_at"`
}

type TaskFilter struct {
	TeamID     *int64
	Status     *string
	AssigneeID *int64
	Limit      uint64
	Offset     uint64
}

type TeamStats struct {
	TeamName     string `json:"team_name"`
	Participants int    `json:"participants"`
	DoneTasks    int    `json:"done_tasks_last_7_days"`
}

type TaskRow struct {
	ID         int64  `json:"id"`
	TeamID     int64  `json:"team_id"`
	Title      string `json:"title"`
	Status     string `json:"status"`
	AssigneeID *int64 `json:"assignee_id"`
	CreatedAt  string `json:"created_at"`
}

type TaskHistoryRow struct {
	FieldName string  `json:"field_name"`
	OldValue  *string `json:"old_value"`
	NewValue  *string `json:"new_value"`
	ChangedBy int64   `json:"changed_by"`
	ChangedAt string  `json:"changed_at"`
}
