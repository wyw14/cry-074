package middleware

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

var ErrRequestBudgetExceeded = errors.New("request processing budget exceeded")

type DeadlinePolicy struct {
	budget time.Duration
}

func NewDeadlinePolicy(budget time.Duration) DeadlinePolicy {
	return DeadlinePolicy{budget: budget}
}

func (policy DeadlinePolicy) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if policy.budget <= 0 {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"code": "REQUEST_BUDGET_DISABLED", "message": "请求处理时限未正确配置",
				"field_errors": []any{}, "request_id": CurrentRequestID(c),
			})
			return
		}
		deadline := time.Now().Add(policy.budget)
		requestContext, release := context.WithDeadlineCause(c.Request.Context(), deadline, ErrRequestBudgetExceeded)
		defer release()
		c.Request = c.Request.Clone(requestContext)
		c.Header("X-Request-Deadline", deadline.UTC().Format(time.RFC3339Nano))
		c.Next()
	}
}
