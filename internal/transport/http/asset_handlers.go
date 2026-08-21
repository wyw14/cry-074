package httptransport

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-074/internal/domain"
	"github.com/wyw14/cry-074/internal/service"
)

func (a *API) uploadAsset(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		respondError(c, domain.NewValidationError("MISSING_ASSET_FILE", "请选择要上传的素材文件"))
		return
	}
	defer file.Close()
	from, err := time.Parse(time.RFC3339, c.PostForm("authorized_from"))
	if err != nil {
		respondError(c, domain.NewValidationError("INVALID_AUTHORIZATION_START", "授权开始时间格式无效"))
		return
	}
	to, err := time.Parse(time.RFC3339, c.PostForm("authorized_to"))
	if err != nil {
		respondError(c, domain.NewValidationError("INVALID_AUTHORIZATION_END", "授权结束时间格式无效"))
		return
	}
	asset, err := a.Assets.Register(c.Request.Context(), operationFrom(c), service.RegisterAssetInput{
		Name: c.DefaultPostForm("name", header.Filename), MediaType: header.Header.Get("Content-Type"),
		AuthorizedFrom: from, AuthorizedTo: to, UsageScopes: c.PostFormArray("usage_scope"),
		ReplacementIDs: c.PostFormArray("replacement_id"), Reader: file,
	})
	writeCommandResult(c, http.StatusCreated, asset, err)
}

func (a *API) assetImpact(c *gin.Context) {
	at := time.Now().UTC()
	if value := c.Query("at"); value != "" {
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			respondError(c, domain.NewValidationError("INVALID_IMPACT_TIME", "影响分析时间格式无效"))
			return
		}
		at = parsed
	}
	impact, candidates, err := a.Assets.Impact(c.Request.Context(), c.Param("id"), c.Query("channel"), at)
	writeCommandResult(c, http.StatusOK, gin.H{"impact": impact, "replacement_candidates": candidates}, err)
}

type replaceAssetRequest struct {
	OldAssetID string `json:"old_asset_id" validate:"required"`
	NewAssetID string `json:"new_asset_id" validate:"required"`
	Revision   int64  `json:"revision" validate:"gt=0"`
}

func (a *API) replaceAsset(c *gin.Context) {
	var request replaceAssetRequest
	if !decodeCommand(a, c, &request, invalidCommand{code: "INVALID_ASSET_REPLACEMENT", message: "素材替换请求无效"}) {
		return
	}
	campaign, err := a.Assets.ReplaceAcrossCampaign(c.Request.Context(), operationFrom(c), c.Param("id"), request.OldAssetID, request.NewAssetID, request.Revision)
	writeCommandResult(c, http.StatusOK, campaign, err)
}
