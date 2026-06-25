package app

import (
	"net"
	"net/http"
	v1 "taskmanager/pkg/api/v1"
	"taskmanager/pkg/db"
	"taskmanager/pkg/service"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type diContainer struct {
	Repo   *db.Repository
	Server *http.Server
	Cache  db.Cache
}

func NewDiContainer() *diContainer {
	return &diContainer{}
}

func (d *diContainer) NewRepo(config *Config) (*db.Repository, error) {
	if d.Repo == nil {
		database, err := db.NewMySQLDB(config.DbUri)
		if err != nil {
			return nil, err
		}
		d.Repo = db.NewRepository(database)
	}
	return d.Repo, nil
}

func (d *diContainer) NewCache(config *Config) (db.Cache, error) {
	if d.Cache == nil {
		cache, err := db.NewRedisCache(config.RedisAddress)
		if err != nil {
			return nil, err
		}
		d.Cache = cache
	}
	return d.Cache, nil
}

func (d *diContainer) NewServer(config *Config) (*http.Server, error) {
	if d.Server == nil {
		r := chi.NewRouter()
		r.Use(middleware.Logger)
		r.Use(middleware.Recoverer)
		authSvc, err := d.NewAuthService(config)
		if err != nil {
			return nil, err
		}
		teamSvc, err := d.NewTeamService(config)
		if err != nil {
			return nil, err
		}
		taskSvc, err := d.NewTaskService(config)
		if err != nil {
			return nil, err
		}
		apiHandler := v1.NewApi(authSvc, teamSvc, taskSvc)

		r.Use(v1.MetricsMiddleware)

		r.Route("/api/v1", func(r chi.Router) {
			r.Post("/register", apiHandler.Register)
			r.Post("/login", apiHandler.Login)

			r.Group(func(r chi.Router) {
				r.Use(v1.AuthMiddleware(config.JwtSecret))
				r.Use(v1.UserRateLimitMiddleware)

				r.Post("/teams", apiHandler.CreateTeam)
				r.Get("/teams", apiHandler.GetTeams)
				r.Post("/teams/{id}/invite", apiHandler.InviteUser)

				r.Post("/tasks", apiHandler.CreateTask)
				r.Get("/tasks", apiHandler.GetTasks)
				r.Put("/tasks/{id}", apiHandler.UpdateTask)
				r.Get("/tasks/{id}/history", apiHandler.GetTaskHistory)
			})
		})

		r.Handle("/metrics", promhttp.Handler())

		d.Server = &http.Server{
			Addr:              net.JoinHostPort("", config.HttpPort),
			Handler:           r,
			ReadHeaderTimeout: 5 * time.Second,
		}
	}
	return d.Server, nil
}

func (d *diContainer) NewAuthService(config *Config) (service.AuthService, error) {
	repo, err := d.NewRepo(config)
	if err != nil {
		return nil, err
	}
	return service.NewAuthService(repo, config.JwtSecret), nil
}

func (d *diContainer) NewTeamService(config *Config) (service.TeamService, error) {
	repo, err := d.NewRepo(config)
	if err != nil {
		return nil, err
	}
	emailSvc := d.NewEmailService()
	return service.NewTeamService(repo, repo, emailSvc), nil
}

func (d *diContainer) NewTaskService(config *Config) (service.TaskService, error) {
	repo, err := d.NewRepo(config)
	if err != nil {
		return nil, err
	}
	cache, err := d.NewCache(config)
	if err != nil {
		return nil, err
	}
	return service.NewTaskService(repo, repo, cache), nil
}

func (d *diContainer) NewEmailService() service.EmailService {
	return service.NewEmailService()
}
