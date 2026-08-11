package http

import (
	apiv1 "github.com/M2IE/Interactive-onboarding/gen/rest/v1/go/admin"
	"github.com/M2IE/Interactive-onboarding/services/admin/internal/delivery/http/analytics"
	"github.com/M2IE/Interactive-onboarding/services/admin/internal/delivery/http/projects"
	"github.com/M2IE/Interactive-onboarding/services/admin/internal/delivery/http/publishes"
	"github.com/M2IE/Interactive-onboarding/services/admin/internal/delivery/http/scenarios"
	"github.com/M2IE/Interactive-onboarding/services/admin/internal/delivery/http/steps"
)

type IService interface {
	scenarios.IScenarioService
	projects.IProjectService
}

type Handler struct {
	*scenarios.ScenarioHandler
	*projects.ProjectHandler
}

func NewHandler(s IService) apiv1.ServerInterface {
	return apiv1.NewStrictHandler(Handler{
		ScenarioHandler: scenarios.NewScenarioHandler(s),
		ProjectHandler:  projects.NewProjectHandler(s),
	}, nil)
}
