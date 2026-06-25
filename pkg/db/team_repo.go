package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
)

var ErrTeamNotFound = errors.New("team not found")

type TeamRepository interface {
	CreateTeamWithOwner(ctx context.Context, name string, userID int64) (int64, error)
	GetTeamsByUserID(ctx context.Context, userID int64) ([]UserTeamRow, error)
	GetMemberRole(ctx context.Context, teamID, userID int64) (string, error)
	AddTeamMember(ctx context.Context, teamID, userID int64, role string) error
}

var _ TeamRepository = (*Repository)(nil)

func (r *Repository) CreateTeamWithOwner(ctx context.Context, name string, userID int64) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	teamQuery, teamArgs, err := sq.Insert("teams").
		Columns("name", "created_by").
		Values(name, userID).
		PlaceholderFormat(sq.Question).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("build team query: %w", err)
	}

	res, err := tx.ExecContext(ctx, teamQuery, teamArgs...)
	if err != nil {
		return 0, fmt.Errorf("insert team: %w", err)
	}

	teamID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get team id: %w", err)
	}

	memberQuery, memberArgs, err := sq.Insert("team_members").
		Columns("team_id", "user_id", "role").
		Values(teamID, userID, "owner").
		PlaceholderFormat(sq.Question).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("build member query: %w", err)
	}

	if _, err := tx.ExecContext(ctx, memberQuery, memberArgs...); err != nil {
		return 0, fmt.Errorf("insert team owner: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit tx: %w", err)
	}

	return teamID, nil
}

func (r *Repository) GetTeamsByUserID(ctx context.Context, userID int64) ([]UserTeamRow, error) {
	query, args, err := sq.Select("t.id", "t.name", "tm.role", "t.created_at").
		From("teams t").
		Join("team_members tm ON t.id = tm.team_id").
		Where(sq.Eq{"tm.user_id": userID}).
		PlaceholderFormat(sq.Question).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query teams: %w", err)
	}
	defer rows.Close()

	var teams []UserTeamRow
	for rows.Next() {
		var row UserTeamRow
		if err := rows.Scan(&row.TeamID, &row.Name, &row.Role, &row.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan team: %w", err)
		}
		teams = append(teams, row)
	}

	return teams, rows.Err()
}

func (r *Repository) GetMemberRole(ctx context.Context, teamID, userID int64) (string, error) {
	query, args, err := sq.Select("role").
		From("team_members").
		Where(sq.Eq{"team_id": teamID, "user_id": userID}).
		PlaceholderFormat(sq.Question).
		ToSql()

	if err != nil {
		return "", fmt.Errorf("build query: %w", err)
	}

	var role string
	err = r.db.QueryRowContext(ctx, query, args...).Scan(&role)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrTeamNotFound
		}
		return "", fmt.Errorf("scan role: %w", err)
	}

	return role, nil
}

func (r *Repository) AddTeamMember(ctx context.Context, teamID, userID int64, role string) error {
	query, args, err := sq.Insert("team_members").
		Columns("team_id", "user_id", "role").
		Values(teamID, userID, role).
		PlaceholderFormat(sq.Question).
		ToSql()

	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("exec insert: %w", err)
	}

	return nil
}
