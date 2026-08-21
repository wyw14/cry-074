package httptransport

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-074/internal/domain"
	appmiddleware "github.com/wyw14/cry-074/internal/middleware"
)

func (a *API) dashboardMetrics(c *gin.Context) {
	metrics, err := a.Dashboard.Metrics(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, metrics)
}

func (a *API) listTodos(c *gin.Context) {
	items, err := a.Dashboard.Todos(c.Request.Context(), appmiddleware.CurrentActor(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

type reminderRequest struct {
	Recipient   string `json:"recipient" validate:"required"`
	BeforeHours int    `json:"before_hours" validate:"gte=1,lte=720"`
}

func (a *API) scheduleReminder(c *gin.Context) {
	var request reminderRequest
	if err := c.ShouldBindJSON(&request); err != nil || a.validate.Struct(request) != nil {
		respondError(c, domain.NewValidationError("INVALID_REMINDER", "发布时间提醒请求无效"))
		return
	}
	reminder, err := a.Dashboard.ScheduleReleaseReminder(c.Request.Context(), operationFrom(c), c.Param("id"), request.Recipient, time.Duration(request.BeforeHours)*time.Hour)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, reminder)
}

func (a *API) dispatchReminders(c *gin.Context) {
	count, err := a.Dashboard.DispatchDueReminders(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"dispatched": count})
}
