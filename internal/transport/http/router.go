package httptransport

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	appmiddleware "github.com/wyw14/cry-074/internal/middleware"
	"go.uber.org/zap"
)

type endpoint struct {
	method  string
	path    string
	handler gin.HandlerFunc
}

func NewRouter(api *API, logger *zap.Logger, timeout time.Duration) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	boundary := appmiddleware.LocalBrowserBoundary()
	requestIdentity := appmiddleware.NewRequestIdentity()
	deadline := appmiddleware.NewDeadlinePolicy(timeout)
	engine.Use(
		requestIdentity.Middleware(),
		appmiddleware.Recovery(logger),
		appmiddleware.Logging(logger),
		boundary.Protect(),
		deadline.Middleware(),
	)
	registerProbeEndpoints(engine, api)
	registerBusinessEndpoints(engine.Group("/api/v1", appmiddleware.RequireActor()), businessEndpoints(api))
	return engine
}

func registerProbeEndpoints(engine *gin.Engine, api *API) {
	engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "component": "campaign-production"})
	})
	engine.GET("/readyz", func(c *gin.Context) {
		if err := api.readiness(); err == nil {
			c.JSON(http.StatusOK, gin.H{"status": "ready"})
			return
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "unavailable", "request_id": appmiddleware.CurrentRequestID(c),
		})
	})
}

func registerBusinessEndpoints(group *gin.RouterGroup, endpoints []endpoint) {
	for _, item := range endpoints {
		group.Handle(item.method, item.path, item.handler)
	}
}

func businessEndpoints(api *API) []endpoint {
	return []endpoint{
		{http.MethodPost, "/campaigns", api.createCampaign},
		{http.MethodGet, "/campaigns", api.listCampaigns},
		{http.MethodGet, "/campaigns/:id", api.getCampaign},
		{http.MethodPatch, "/campaigns/:id/window", api.updateCampaignWindow},
		{http.MethodPost, "/campaigns/:id/versions", api.deriveCampaignVersion},
		{http.MethodPost, "/campaigns/:id/template", api.applyTemplate},
		{http.MethodPatch, "/campaigns/:id/drafts/:channel/:dimension", api.patchDraft},
		{http.MethodPost, "/campaigns/:id/drafts/:channel/:dimension/sync", api.syncDraft},
		{http.MethodGet, "/campaigns/:id/differences", api.compareDrafts},
		{http.MethodPost, "/campaigns/:id/copy-replacements", api.batchReplaceCopy},
		{http.MethodPost, "/campaigns/:id/review-actions", api.reviewCampaign},
		{http.MethodPost, "/campaigns/:id/snapshots", api.captureSnapshot},
		{http.MethodPost, "/campaigns/:id/restore", api.restoreSnapshot},
		{http.MethodGet, "/campaigns/:id/snapshots", api.listSnapshots},
		{http.MethodGet, "/campaigns/:id/snapshot-differences", api.compareSnapshots},
		{http.MethodGet, "/campaigns/:id/audit", api.listAudit},
		{http.MethodPost, "/templates", api.saveTemplate},
		{http.MethodGet, "/templates", api.listTemplates},
		{http.MethodPost, "/assets", api.uploadAsset},
		{http.MethodGet, "/assets/:id/impact", api.assetImpact},
		{http.MethodPost, "/campaigns/:id/asset-replacements", api.replaceAsset},
		{http.MethodPost, "/exports", api.createExport},
		{http.MethodGet, "/exports", api.listExports},
		{http.MethodPost, "/exports/:id/process", api.processExport},
		{http.MethodGet, "/dashboard/metrics", api.dashboardMetrics},
		{http.MethodGet, "/dashboard/todos", api.listTodos},
		{http.MethodPost, "/campaigns/:id/reminders", api.scheduleReminder},
		{http.MethodPost, "/reminders/dispatch", api.dispatchReminders},
	}
}
