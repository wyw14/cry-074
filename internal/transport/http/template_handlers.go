package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-074/internal/domain"
)

func (a *API) saveTemplate(c *gin.Context) {
	var template domain.CampaignTemplate
	if !decodeCommand(a, c, &template, invalidCommand{code: "INVALID_TEMPLATE_JSON", message: "模板内容无法解析"}) {
		return
	}
	result, err := a.Templates.Save(c.Request.Context(), operationFrom(c), template)
	writeCommandResult(c, http.StatusCreated, result, err)
}

func (a *API) listTemplates(c *gin.Context) {
	items, err := a.Templates.List(c.Request.Context())
	writeCommandResult(c, http.StatusOK, gin.H{"items": items}, err)
}

type applyTemplateRequest struct {
	TemplateID string            `json:"template_id" validate:"required"`
	Variables  map[string]string `json:"variables"`
	Revision   int64             `json:"revision" validate:"gt=0"`
}

func (a *API) applyTemplate(c *gin.Context) {
	var request applyTemplateRequest
	if !decodeCommand(a, c, &request, invalidCommand{code: "INVALID_TEMPLATE_APPLICATION", message: "模板应用请求不完整"}) {
		return
	}
	campaign, err := a.Templates.Apply(c.Request.Context(), operationFrom(c), c.Param("id"), request.TemplateID, request.Variables, request.Revision)
	writeCommandResult(c, http.StatusOK, campaign, err)
}
