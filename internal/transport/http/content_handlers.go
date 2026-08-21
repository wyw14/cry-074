package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-074/internal/domain"
)

type patchDraftRequest struct {
	Revision      int64                         `json:"revision" validate:"gt=0"`
	CopyFields    map[string]string             `json:"copy_fields"`
	AssetBindings map[string]string             `json:"asset_bindings"`
	Regions       map[string]domain.RegionValue `json:"regions"`
}

func (a *API) patchDraft(c *gin.Context) {
	var request patchDraftRequest
	if !decodeCommand(a, c, &request, invalidCommand{code: "INVALID_DRAFT_PATCH", message: "草稿修改请求无效"}) {
		return
	}
	draft, err := a.Content.PatchDraft(c.Request.Context(), operationFrom(c), c.Param("id"), c.Param("channel"), c.Param("dimension"), request.Revision, domain.ContentPatch{
		CopyFields: request.CopyFields, AssetBindings: request.AssetBindings, Regions: request.Regions,
	})
	writeCommandResult(c, http.StatusOK, draft, err)
}

type syncDraftRequest struct {
	Revision int64 `json:"revision" validate:"gt=0"`
}

func (a *API) syncDraft(c *gin.Context) {
	var request syncDraftRequest
	if !decodeCommand(a, c, &request, invalidCommand{code: "INVALID_SYNC", message: "同步请求缺少专题版本"}) {
		return
	}
	key := domain.DraftKey(c.Param("channel"), c.Param("dimension"))
	result, err := a.Content.SyncFrom(c.Request.Context(), operationFrom(c), c.Param("id"), key, request.Revision)
	writeCommandResult(c, http.StatusOK, result, err)
}

func (a *API) compareDrafts(c *gin.Context) {
	items, err := a.Content.Difference(c.Request.Context(), c.Param("id"), c.Query("left"), c.Query("right"))
	writeCommandResult(c, http.StatusOK, gin.H{"items": items}, err)
}
