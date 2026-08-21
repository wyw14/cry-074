package application

import (
	"context"
	"io"
	"time"

	"github.com/wyw14/cry-074/internal/domain"
)

type PageRequest struct {
	Page      int
	PageSize  int
	Sort      string
	Direction string
	Filters   map[string]string
}

func (request PageRequest) Normalize(allowedSort map[string]struct{}, allowedFilters map[string]struct{}) PageRequest {
	request.Page = bounded(request.Page, 1, 1<<30)
	request.PageSize = bounded(request.PageSize, 20, 100)
	if _, allowed := allowedSort[request.Sort]; !allowed {
		request.Sort = "updated_at"
	}
	if request.Direction != "asc" {
		request.Direction = "desc"
	}
	filtered := make(map[string]string, len(request.Filters))
	for name, value := range request.Filters {
		_, allowed := allowedFilters[name]
		if allowed && value != "" {
			filtered[name] = value
		}
	}
	request.Filters = filtered
	return request
}

func bounded(value, fallback, maximum int) int {
	if value < 1 {
		return fallback
	}
	if value > maximum {
		return maximum
	}
	return value
}

type Page[T any] struct {
	Items      []T `json:"items"`
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

type TransactionBoundary interface {
	WithinTransaction(context.Context, func(context.Context) error) error
}

type CampaignRecords interface {
	CreateCampaign(context.Context, domain.Campaign, string) error
	GetCampaign(context.Context, string) (domain.Campaign, error)
	GetCampaignByCode(context.Context, string) (domain.Campaign, error)
	UpdateCampaign(context.Context, domain.Campaign, int64) error
	ListCampaigns(context.Context, PageRequest) (Page[domain.Campaign], error)
}

type TemplateCatalog interface {
	SaveTemplate(context.Context, domain.CampaignTemplate) error
	GetTemplate(context.Context, string) (domain.CampaignTemplate, error)
	ListTemplates(context.Context) ([]domain.CampaignTemplate, error)
}

type AssetCatalog interface {
	SaveAsset(context.Context, domain.Asset, int64) error
	GetAsset(context.Context, string) (domain.Asset, error)
	ListAssets(context.Context) ([]domain.Asset, error)
	FindAssetUsage(context.Context, string) ([]domain.AssetImpact, error)
}

type DeliveryQueue interface {
	CreateExportTask(context.Context, domain.ExportTask) error
	GetExportTask(context.Context, string) (domain.ExportTask, error)
	GetExportTaskByKey(context.Context, string) (domain.ExportTask, error)
	UpdateExportTask(context.Context, domain.ExportTask) error
	ListExportTasks(context.Context, PageRequest) (Page[domain.ExportTask], error)
}

type HistoryLedger interface {
	CreateSnapshot(context.Context, domain.VersionSnapshot) error
	GetSnapshot(context.Context, string) (domain.VersionSnapshot, error)
	ListSnapshots(context.Context, string) ([]domain.VersionSnapshot, error)
	AppendAudit(context.Context, domain.AuditEvent) error
	ListAudit(context.Context, string, PageRequest) (Page[domain.AuditEvent], error)
}

type WorkQueue interface {
	SaveTodo(context.Context, domain.TodoItem) error
	ListTodos(context.Context, string) ([]domain.TodoItem, error)
	SaveReminder(context.Context, domain.ReleaseReminder) error
	ListDueReminders(context.Context, time.Time) ([]domain.ReleaseReminder, error)
}

type Store interface {
	TransactionBoundary
	CampaignRecords
	TemplateCatalog
	AssetCatalog
	DeliveryQueue
	HistoryLedger
	WorkQueue
}

type Clock interface {
	Now() time.Time
}

type FileStore interface {
	Save(context.Context, string, string, io.Reader, int64) (string, int64, string, error)
	Open(context.Context, string) (io.ReadCloser, error)
	Delete(context.Context, string) error
}

type PackageFile struct {
	Path    string
	Content []byte
}

type PackageWriter interface {
	Write(context.Context, domain.ExportTask, []PackageFile) (string, string, error)
}

type Notification struct {
	Recipient string         `json:"recipient"`
	Kind      string         `json:"kind"`
	Subject   string         `json:"subject"`
	Body      string         `json:"body"`
	Metadata  map[string]any `json:"metadata"`
}

type Notifier interface {
	Notify(context.Context, Notification) error
}

type CallbackEvent struct {
	Topic      string         `json:"topic"`
	ResourceID string         `json:"resource_id"`
	OccurredAt time.Time      `json:"occurred_at"`
	Payload    map[string]any `json:"payload"`
}

type CallbackPublisher interface {
	Publish(context.Context, CallbackEvent) error
}

type Checksummer interface {
	Bytes([]byte) string
	Reader(io.Reader) (string, error)
}
