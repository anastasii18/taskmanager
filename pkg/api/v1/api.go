package v1

import (
	"taskmanager/pkg/service"
)

type Api struct {
	authService service.AuthService
	teamService service.TeamService
	taskService service.TaskService
}

func NewApi(authService service.AuthService, teamService service.TeamService, taskService service.TaskService) *Api {
	return &Api{
		authService: authService,
		teamService: teamService,
		taskService: taskService,
	}
}
