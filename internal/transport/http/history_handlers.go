package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type captureSnapshotRequest struct {
	Reason string `json:"reason" validate:"required,min=4,max=500"`
}

func (a *API) captureSnapshot(c *gin.Context) {
	var request captureSnapshotRequest
	if !decodeCommand(a, c, &request, invalidCommand{code: "INVALID_SNAPSHOT_REASON", message: "快照原因无效"}) {
		return
	}
	snapshot, err := a.Versions.Capture(c.Request.Context(), operationFrom(c), c.Param("id"), request.Reason)
	writeCommandResult(c, http.StatusCreated, snapshot, err)
}

type restoreSnapshotRequest struct {
	SnapshotID string `json:"snapshot_id" validate:"required"`
	Revision   int64  `json:"revision" validate:"gt=0"`
	Reason     string `json:"reason" validate:"required,min=4,max=500"`
}

func (a *API) restoreSnapshot(c *gin.Context) {
	var request restoreSnapshotRequest
	if !decodeCommand(a, c, &request, invalidCommand{code: "INVALID_RESTORE_REQUEST", message: "版本恢复请求无效"}) {
		return
	}
	campaign, err := a.Versions.Restore(c.Request.Context(), operationFrom(c), c.Param("id"), request.SnapshotID, request.Revision, request.Reason)
	writeCommandResult(c, http.StatusOK, campaign, err)
}

func (a *API) listSnapshots(c *gin.Context) {
	items, err := a.Versions.List(c.Request.Context(), c.Param("id"))
	writeCommandResult(c, http.StatusOK, gin.H{"items": items}, err)
}

func (a *API) compareSnapshots(c *gin.Context) {
	items, err := a.Versions.Compare(c.Request.Context(), c.Query("left"), c.Query("right"))
	writeCommandResult(c, http.StatusOK, gin.H{"items": items}, err)
}

func (a *API) listAudit(c *gin.Context) {
	page, err := a.Versions.Audit(c.Request.Context(), c.Param("id"), pageRequest(c, "actor_id", "action"))
	writeCommandResult(c, http.StatusOK, page, err)
}
