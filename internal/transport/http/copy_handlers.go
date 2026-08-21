package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-074/internal/domain"
)

type batchReplaceRequest struct {
	Revision int64                        `json:"revision" validate:"gt=0"`
	Rules    []domain.ReplacementRule     `json:"rules" validate:"required,min=1"`
	Policies map[string]domain.CopyPolicy `json:"policies" validate:"required"`
}

func (a *API) batchReplaceCopy(c *gin.Context) {
	var request batchReplaceRequest
	if !decodeCommand(a, c, &request, invalidCommand{code: "INVALID_COPY_REPLACEMENT", message: "批量替换规则无效"}) {
		return
	}
	result, err := a.Copy.BatchReplace(c.Request.Context(), operationFrom(c), c.Param("id"), request.Revision, request.Rules, request.Policies)
	writeCommandResult(c, http.StatusOK, result, err)
}
