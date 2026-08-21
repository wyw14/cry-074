package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-074/internal/domain"
)

type reviewRequest struct {
	Revision int64               `json:"revision" validate:"gt=0"`
	Action   domain.ReviewAction `json:"action" validate:"required"`
	Comment  string              `json:"comment" validate:"max=2000"`
}

func (a *API) reviewCampaign(c *gin.Context) {
	var request reviewRequest
	if !decodeCommand(a, c, &request, invalidCommand{code: "INVALID_REVIEW_ACTION", message: "审核操作请求无效"}) {
		return
	}
	decision, err := a.Reviews.Transition(c.Request.Context(), operationFrom(c), c.Param("id"), request.Revision, request.Action, request.Comment)
	writeCommandResult(c, http.StatusOK, decision, err)
}
