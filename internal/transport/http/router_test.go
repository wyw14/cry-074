package httptransport_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/platform"
	"github.com/wyw14/cry-074/internal/repository/memory"
	"github.com/wyw14/cry-074/internal/service"
	httptransport "github.com/wyw14/cry-074/internal/transport/http"
	"go.uber.org/zap"
)

type discardNotifier struct{}

func (discardNotifier) Notify(context.Context, application.Notification) error { return nil }

func testRouter(t *testing.T) http.Handler {
	t.Helper()
	store := memory.NewStore()
	clock := platform.NewFrozenTimeline(time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC))
	notifier := discardNotifier{}
	checksum := platform.SHA256Checksummer{}
	campaigns := service.NewCampaignService(store, clock)
	api := httptransport.NewAPI(httptransport.Dependencies{
		Campaigns: campaigns,
		Templates: service.NewTemplateService(store, clock),
		Content:   service.NewContentService(store, clock),
		Copy:      service.NewCopyService(store, clock),
		Reviews:   service.NewReviewService(store, clock, checksum, notifier),
		Exports:   service.NewExportService(store, clock, platform.LocalPackageWriter{Root: t.TempDir()}),
		Assets:    service.NewAssetService(store, platform.NewLocalFileStore(t.TempDir(), []string{"image/png"}), clock, 1024*1024),
		Versions:  service.NewVersionService(store, clock, checksum),
		Dashboard: service.NewDashboardService(store, clock, notifier),
	})
	return httptransport.NewRouter(api, zap.NewNop(), 5*time.Second)
}

func TestCampaignHTTPCreateThenListWithWhitelistFilters(t *testing.T) {
	router := testRouter(t)
	payload := map[string]any{
		"code": "city-festival", "name": "城市生活节", "starts_at": "2026-08-23T08:00:00Z", "ends_at": "2026-08-25T08:00:00Z",
		"channels": []map[string]any{{
			"channel_code": "web", "display_name": "官网", "allowed_formats": []string{"png"},
			"dimensions": []map[string]any{{"code": "hero", "width": 1200, "height": 480, "label": "主视觉"}},
		}},
	}
	body, _ := json.Marshal(payload)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/campaigns", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Actor-ID", "operator-1")
	request.Header.Set("X-Actor-Role", "operator")
	request.Header.Set("X-Request-ID", "http-create-1")
	request.Header.Set("Idempotency-Key", "http-create-key")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", response.Code, response.Body.String())
	}
	if response.Header().Get("X-Request-ID") != "http-create-1" {
		t.Fatalf("request id not propagated: %s", response.Header().Get("X-Request-ID"))
	}
	list := httptest.NewRequest(http.MethodGet, "/api/v1/campaigns?page=1&page_size=10&sort=name&direction=asc&state=draft&unknown=ignored", nil)
	list.Header.Set("X-Actor-ID", "reviewer-1")
	list.Header.Set("X-Actor-Role", "reviewer")
	listResponse := httptest.NewRecorder()
	router.ServeHTTP(listResponse, list)
	if listResponse.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listResponse.Code, listResponse.Body.String())
	}
	var page struct {
		TotalItems int `json:"total_items"`
		Items      []struct {
			Code string `json:"code"`
		} `json:"items"`
	}
	if err := json.Unmarshal(listResponse.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.TotalItems != 1 || len(page.Items) != 1 || page.Items[0].Code != "city-festival" {
		t.Fatalf("unexpected page: %#v", page)
	}
}

func TestAPIErrorContainsStableShapeAndRequestID(t *testing.T) {
	router := testRouter(t)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/campaigns", bytes.NewBufferString(`{"code":"x"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Actor-ID", "operator-1")
	request.Header.Set("X-Actor-Role", "operator")
	request.Header.Set("X-Request-ID", "invalid-campaign-request")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	var errorBody map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &errorBody); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"code", "message", "field_errors", "request_id"} {
		if _, exists := errorBody[key]; !exists {
			t.Fatalf("error response missing %s: %#v", key, errorBody)
		}
	}
	if errorBody["request_id"] != "invalid-campaign-request" {
		t.Fatalf("unexpected request id: %#v", errorBody)
	}
}

func TestAPIRejectsMissingActorBeforeBusinessHandler(t *testing.T) {
	router := testRouter(t)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/campaigns", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
