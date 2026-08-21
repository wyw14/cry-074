package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-074/internal/domain"
)

type invalidCommand struct {
	code    string
	message string
}

func decodeCommand[T any](api *API, c *gin.Context, target *T, invalid invalidCommand) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		respondError(c, domain.NewValidationError(invalid.code, invalid.message,
			domain.FieldViolation{Field: "body", Message: "请求体不是有效的 JSON"}))
		return false
	}
	if err := api.validate.Struct(target); err != nil {
		respondError(c, domain.NewValidationError(invalid.code, invalid.message,
			domain.FieldViolation{Field: "body", Message: "请求字段不满足业务约束"}))
		return false
	}
	return true
}

func writeCommandResult(c *gin.Context, status int, result any, err error) {
	if err != nil {
		respondError(c, err)
		return
	}
	if result == nil {
		c.Status(http.StatusNoContent)
		return
	}
	c.JSON(status, result)
}
