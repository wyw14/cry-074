package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type ExportState string

const (
	ExportQueued     ExportState = "queued"
	ExportValidating ExportState = "validating"
	ExportPackaging  ExportState = "packaging"
	ExportCompleted  ExportState = "completed"
	ExportFailed     ExportState = "failed"
	ExportCancelled  ExportState = "cancelled"
)

type CompressionPreset struct {
	Name        string `json:"name"`
	Quality     int    `json:"quality"`
	MaxBytes    int64  `json:"max_bytes"`
	StripMeta   bool   `json:"strip_metadata"`
	ArchiveMode string `json:"archive_mode"`
}

func (p CompressionPreset) Validate() error {
	if p.Quality < 1 || p.Quality > 100 || p.MaxBytes <= 0 {
		return NewValidationError("INVALID_COMPRESSION_PRESET", "压缩预设无效")
	}
	if p.ArchiveMode != "zip" && p.ArchiveMode != "directory" {
		return NewValidationError("INVALID_ARCHIVE_MODE", "交付包模式仅支持 zip 或 directory")
	}
	return nil
}

type ExportTask struct {
	ID             string            `json:"id"`
	CampaignID     string            `json:"campaign_id"`
	CampaignRev    int64             `json:"campaign_revision"`
	Channels       []string          `json:"channels"`
	Format         string            `json:"format"`
	Preset         CompressionPreset `json:"preset"`
	State          ExportState       `json:"state"`
	PackagePath    string            `json:"package_path,omitempty"`
	PackageSHA256  string            `json:"package_sha256,omitempty"`
	FailureCode    string            `json:"failure_code,omitempty"`
	FailureMessage string            `json:"failure_message,omitempty"`
	IdempotencyKey string            `json:"idempotency_key"`
	CreatedBy      string            `json:"created_by"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

func (t ExportTask) Validate() error {
	if t.CampaignID == "" || t.CampaignRev <= 0 || len(t.Channels) == 0 {
		return NewValidationError("INVALID_EXPORT_TASK", "导出专题、版本和渠道不能为空")
	}
	if t.Format != "png" && t.Format != "jpeg" && t.Format != "webp" && t.Format != "mixed" {
		return NewValidationError("INVALID_EXPORT_FORMAT", "导出格式不受支持")
	}
	if strings.TrimSpace(t.IdempotencyKey) == "" {
		return NewValidationError("MISSING_IDEMPOTENCY_KEY", "导出任务必须提供幂等键")
	}
	return t.Preset.Validate()
}

type ResourceIssue struct {
	ChannelCode string `json:"channel_code"`
	DraftKey    string `json:"draft_key"`
	Resource    string `json:"resource"`
	Code        string `json:"code"`
	Message     string `json:"message"`
}

type ExportValidation struct {
	CampaignID string          `json:"campaign_id"`
	Issues     []ResourceIssue `json:"issues"`
	CheckedAt  time.Time       `json:"checked_at"`
}

func (v ExportValidation) Valid() bool { return len(v.Issues) == 0 }

func (v *ExportValidation) Add(issue ResourceIssue) {
	v.Issues = append(v.Issues, issue)
}

func (v *ExportValidation) Sort() {
	sort.Slice(v.Issues, func(i, j int) bool {
		left := fmt.Sprintf("%s:%s:%s", v.Issues[i].ChannelCode, v.Issues[i].DraftKey, v.Issues[i].Resource)
		right := fmt.Sprintf("%s:%s:%s", v.Issues[j].ChannelCode, v.Issues[j].DraftKey, v.Issues[j].Resource)
		return left < right
	})
}
