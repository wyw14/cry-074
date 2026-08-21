package httptransport

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-074/internal/domain"
	appmiddleware "github.com/wyw14/cry-074/internal/middleware"
	"github.com/wyw14/cry-074/internal/service"
)

type errorResponse struct {
	Code        string                  `json:"code"`
	Message     string                  `json:"message"`
	FieldErrors []domain.FieldViolation `json:"field_errors"`
	RequestID   string                  `json:"request_id"`
}

func respondError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	response := errorResponse{Code: "INTERNAL_ERROR", Message: "服务暂时无法处理请求", FieldErrors: []domain.FieldViolation{}, RequestID: appmiddleware.CurrentRequestID(c)}
	var validation *domain.ValidationError
	switch {
	case errors.As(err, &validation):
		status = http.StatusBadRequest
		response.Code = validation.Code
		response.Message = validation.Message
		response.FieldErrors = validation.Violations
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		response.Code = "NOT_FOUND"
		response.Message = "请求的资源不存在"
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
		response.Code = "FORBIDDEN"
		response.Message = "当前角色无权执行该操作"
	case errors.Is(err, domain.ErrRevisionConflict), errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrIdempotency):
		status = http.StatusConflict
		response.Code = "CONFLICT"
		response.Message = "数据已发生变化，请刷新后重试"
	case errors.Is(err, domain.ErrInvalidTransition):
		status = http.StatusUnprocessableEntity
		response.Code = "INVALID_TRANSITION"
		response.Message = "当前状态不允许执行该操作"
	case errors.Is(err, domain.ErrExpiredAsset), errors.Is(err, domain.ErrMissingResource):
		status = http.StatusUnprocessableEntity
		response.Code = "RESOURCE_UNAVAILABLE"
		response.Message = "专题所需资源不可用"
	case errors.Is(err, c.Request.Context().Err()):
		status = http.StatusGatewayTimeout
		response.Code = "REQUEST_TIMEOUT"
		response.Message = "请求处理超时"
	}
	c.JSON(status, response)
}

func operationFrom(c *gin.Context) serviceOperation {
	return serviceOperation{Actor: appmiddleware.CurrentActor(c), RequestID: appmiddleware.CurrentRequestID(c)}
}

type serviceOperation = service.Operation
