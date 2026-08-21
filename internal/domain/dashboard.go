package domain

import "time"

type DashboardMetrics struct {
	Drafts          int `json:"drafts"`
	WaitingReview   int `json:"waiting_review"`
	Returned        int `json:"returned"`
	Finalized       int `json:"finalized"`
	ExportFailures  int `json:"export_failures"`
	ExpiringAssets  int `json:"expiring_assets"`
	UpcomingRelease int `json:"upcoming_release"`
}

type TodoKind string

const (
	TodoReview       TodoKind = "review"
	TodoRevise       TodoKind = "revise"
	TodoReplaceAsset TodoKind = "replace_asset"
	TodoExportRetry  TodoKind = "export_retry"
)

type TodoItem struct {
	ID         string    `json:"id"`
	Kind       TodoKind  `json:"kind"`
	CampaignID string    `json:"campaign_id"`
	AssigneeID string    `json:"assignee_id"`
	Title      string    `json:"title"`
	DueAt      time.Time `json:"due_at"`
	Priority   int       `json:"priority"`
	Completed  bool      `json:"completed"`
}

type ReleaseReminder struct {
	ID         string    `json:"id"`
	CampaignID string    `json:"campaign_id"`
	Recipient  string    `json:"recipient"`
	RemindAt   time.Time `json:"remind_at"`
	ReleaseAt  time.Time `json:"release_at"`
	SentAt     time.Time `json:"sent_at,omitempty"`
	Revision   int64     `json:"revision"`
}

func (r ReleaseReminder) Due(now time.Time) bool {
	return r.SentAt.IsZero() && !r.RemindAt.After(now) && now.Before(r.ReleaseAt)
}
