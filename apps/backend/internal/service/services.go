package service

import (
	"github.com/EOEboh/taskaroo/internal/lib/job"
	"github.com/EOEboh/taskaroo/internal/repository"
	"github.com/EOEboh/taskaroo/internal/server"
)

type Services struct {
	Auth *AuthService
	Job  *job.JobService
}

func NewServices(s *server.Server, repos *repository.Repositories) (*Services, error) {
	authService := NewAuthService(s)

	return &Services{
		Job:  s.Job,
		Auth: authService,
	}, nil
}
