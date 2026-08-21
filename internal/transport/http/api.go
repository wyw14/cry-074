package httptransport

import (
	"github.com/go-playground/validator/v10"
	"github.com/wyw14/cry-074/internal/service"
)

type API struct {
	Campaigns *service.CampaignService
	Templates *service.TemplateService
	Content   *service.ContentService
	Copy      *service.CopyService
	Reviews   *service.ReviewService
	Exports   *service.ExportService
	Assets    *service.AssetService
	Versions  *service.VersionService
	Dashboard *service.DashboardService
	validate  *validator.Validate
	readiness func() error
}

type Dependencies struct {
	Campaigns *service.CampaignService
	Templates *service.TemplateService
	Content   *service.ContentService
	Copy      *service.CopyService
	Reviews   *service.ReviewService
	Exports   *service.ExportService
	Assets    *service.AssetService
	Versions  *service.VersionService
	Dashboard *service.DashboardService
	Readiness func() error
}

func NewAPI(deps Dependencies) *API {
	ready := deps.Readiness
	if ready == nil {
		ready = func() error { return nil }
	}
	return &API{
		Campaigns: deps.Campaigns, Templates: deps.Templates, Content: deps.Content, Copy: deps.Copy,
		Reviews: deps.Reviews, Exports: deps.Exports, Assets: deps.Assets, Versions: deps.Versions,
		Dashboard: deps.Dashboard, validate: validator.New(), readiness: ready,
	}
}
