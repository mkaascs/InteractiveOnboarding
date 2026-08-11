package service

import (
	"github.com/M2IE/Interactive-onboarding/services/admin/internal/service/projects"
	"github.com/M2IE/Interactive-onboarding/services/admin/internal/service/scenarios"
)

type IInfrastructure interface {
	scenarios.IScenarioInfrastructure
	projects.IProjectInfrastructure
}

type Service struct {
	*scenarios.ScenarioService
	*projects.ProjectService
}

func NewService(infra IInfrastructure) *Service {
	return &Service{
		ScenarioService: scenarios.NewScenarioService(infra),
		ProjectService:  projects.NewProjectService(infra),
	}
}
