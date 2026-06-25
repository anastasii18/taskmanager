package service

import (
	"context"
	"errors"
	"fmt"
	"taskmanager/pkg/db"
)

var (
	ErrPermissionDenied = errors.New("permission denied")
	ErrInvalidRole      = errors.New("invalid role")
)

type TeamService interface {
	CreateTeam(ctx context.Context, userID int64, req CreateTeamRequest) (int64, error)
	GetTeams(ctx context.Context, userID int64) ([]TeamResponse, error)
	InviteUser(ctx context.Context, teamID, inviterID int64, req InviteUserRequest) error
}

type teamService struct {
	teamRepo     db.TeamRepository
	authRepo     db.AuthRepository
	emailService EmailService
}

func NewTeamService(teamRepo db.TeamRepository, authRepo db.AuthRepository, emailService EmailService) TeamService {
	return &teamService{
		teamRepo:     teamRepo,
		authRepo:     authRepo,
		emailService: emailService,
	}
}

func (s *teamService) CreateTeam(ctx context.Context, userID int64, req CreateTeamRequest) (int64, error) {
	return s.teamRepo.CreateTeamWithOwner(ctx, req.Name, userID)
}

func (s *teamService) GetTeams(ctx context.Context, userID int64) ([]TeamResponse, error) {
	rows, err := s.teamRepo.GetTeamsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var res []TeamResponse
	for _, row := range rows {
		res = append(res, TeamResponse{
			ID:        row.TeamID,
			Name:      row.Name,
			Role:      row.Role,
			CreatedAt: row.CreatedAt,
		})
	}

	if res == nil {
		res = make([]TeamResponse, 0)
	}
	return res, nil
}

func (s *teamService) InviteUser(ctx context.Context, teamID, inviterID int64, req InviteUserRequest) error {
	if req.Role != "admin" && req.Role != "member" {
		return ErrInvalidRole
	}

	role, err := s.teamRepo.GetMemberRole(ctx, teamID, inviterID)
	if err != nil {
		return err
	}
	if role != "owner" && role != "admin" {
		return ErrPermissionDenied
	}

	invitee, err := s.authRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return err
	}

	err = s.emailService.SendInvite(req.Email, "Название твоей команды")
	if err != nil {
		// Логируем, но не блокируем инвайт, если email-сервис лежит
		fmt.Printf("Warning: failed to send email: %v\n", err)
	}

	return s.teamRepo.AddTeamMember(ctx, teamID, invitee.ID, req.Role)
}
