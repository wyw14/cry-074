package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-074/internal/domain"
	"github.com/wyw14/cry-074/internal/service"
)

type createExportRequest struct {
	CampaignID     string                   `json:"campaign_id" validate:"required"`
	CampaignRev    int64                    `json:"campaign_revision" validate:"gt=0"`
	Channels       []string                 `json:"channels" validate:"required,min=1"`
	Format         string                   `json:"format" validate:"required"`
	Preset         domain.CompressionPreset `json:"preset" validate:"required"`
	IdempotencyKey string                   `json:"idempotency_key" validate:"required"`
}

func (a *API) createExport(c *gin.Context) {
	var request createExportRequest
	if !decodeCommand(a, c, &request, invalidCommand{code: "INVALID_EXPORT_REQUEST", message: "导出任务请求无效"}) {
		return
	}
	task, err := a.Exports.Create(c.Request.Context(), operationFrom(c), service.CreateExportInput{
		CampaignID: request.CampaignID, CampaignRev: request.CampaignRev, Channels: request.Channels,
		Format: request.Format, Preset: request.Preset, IdempotencyKey: request.IdempotencyKey,
	})
	writeCommandResult(c, http.StatusCreated, task, err)
}

func (a *API) listExports(c *gin.Context) {
	page, err := a.Exports.List(c.Request.Context(), pageRequest(c, "state", "campaign_id", "created_by"))
	writeCommandResult(c, http.StatusOK, page, err)
}

func (a *API) processExport(c *gin.Context) {
	task, err := a.Exports.Process(c.Request.Context(), c.Param("id"))
	writeCommandResult(c, http.StatusOK, task, err)
}
