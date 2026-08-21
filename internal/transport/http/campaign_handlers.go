package httptransport

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-074/internal/domain"
	"github.com/wyw14/cry-074/internal/service"
)

type channelRequest struct {
	ChannelCode    string                 `json:"channel_code" validate:"required"`
	DisplayName    string                 `json:"display_name" validate:"required"`
	RequiredAssets []string               `json:"required_assets"`
	RequiredCopy   []string               `json:"required_copy"`
	AllowedFormats []string               `json:"allowed_formats" validate:"min=1"`
	CopyLimits     map[string]int         `json:"copy_limits"`
	Dimensions     []domain.DimensionSpec `json:"dimensions" validate:"min=1,dive"`
}

type createCampaignRequest struct {
	Code        string           `json:"code" validate:"required,min=3,max=64"`
	Name        string           `json:"name" validate:"required,min=2,max=120"`
	Description string           `json:"description" validate:"max=1000"`
	StartsAt    time.Time        `json:"starts_at" validate:"required"`
	EndsAt      time.Time        `json:"ends_at" validate:"required"`
	TemplateID  string           `json:"template_id"`
	Channels    []channelRequest `json:"channels" validate:"required,min=1,dive"`
}

func (a *API) createCampaign(c *gin.Context) {
	var request createCampaignRequest
	if !decodeCommand(a, c, &request, invalidCommand{code: "INVALID_CAMPAIGN", message: "专题字段未通过校验"}) {
		return
	}
	channels := make([]domain.ChannelSpec, 0, len(request.Channels))
	for _, item := range request.Channels {
		channels = append(channels, domain.ChannelSpec{
			ChannelCode: item.ChannelCode, DisplayName: item.DisplayName, RequiredAssets: item.RequiredAssets,
			RequiredCopy: item.RequiredCopy, AllowedFormats: item.AllowedFormats, CopyLimits: item.CopyLimits, Dimensions: item.Dimensions,
		})
	}
	campaign, err := a.Campaigns.Create(c.Request.Context(), operationFrom(c), service.CreateCampaignInput{
		Code: request.Code, Name: request.Name, Description: request.Description,
		Window: domain.TimeWindow{StartsAt: request.StartsAt, EndsAt: request.EndsAt}, Channels: channels,
		TemplateID: request.TemplateID, IdempotencyKey: c.GetHeader("Idempotency-Key"),
	})
	writeCommandResult(c, http.StatusCreated, campaign, err)
}

func (a *API) listCampaigns(c *gin.Context) {
	page, err := a.Campaigns.List(c.Request.Context(), pageRequest(c, "state", "channel", "owner", "query"))
	writeCommandResult(c, http.StatusOK, page, err)
}

func (a *API) getCampaign(c *gin.Context) {
	campaign, err := a.Campaigns.Get(c.Request.Context(), c.Param("id"))
	writeCommandResult(c, http.StatusOK, campaign, err)
}

type updateWindowRequest struct {
	StartsAt time.Time `json:"starts_at" validate:"required"`
	EndsAt   time.Time `json:"ends_at" validate:"required"`
	Revision int64     `json:"revision" validate:"gt=0"`
}

func (a *API) updateCampaignWindow(c *gin.Context) {
	var request updateWindowRequest
	if !decodeCommand(a, c, &request, invalidCommand{code: "INVALID_WINDOW", message: "发布时间窗口请求无效"}) {
		return
	}
	campaign, err := a.Campaigns.UpdateWindow(c.Request.Context(), operationFrom(c), c.Param("id"), request.Revision, domain.TimeWindow{StartsAt: request.StartsAt, EndsAt: request.EndsAt})
	writeCommandResult(c, http.StatusOK, campaign, err)
}

type deriveVersionRequest struct {
	Code           string `json:"code" validate:"required"`
	Name           string `json:"name" validate:"required"`
	IdempotencyKey string `json:"idempotency_key" validate:"required"`
}

func (a *API) deriveCampaignVersion(c *gin.Context) {
	var request deriveVersionRequest
	if !decodeCommand(a, c, &request, invalidCommand{code: "INVALID_VERSION", message: "新版本信息不完整"}) {
		return
	}
	campaign, err := a.Campaigns.DeriveVersion(c.Request.Context(), operationFrom(c), c.Param("id"), request.Code, request.Name, request.IdempotencyKey)
	writeCommandResult(c, http.StatusCreated, campaign, err)
}

func parseRevision(c *gin.Context) (int64, error) {
	return strconv.ParseInt(c.Query("revision"), 10, 64)
}
