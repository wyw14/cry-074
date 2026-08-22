package platform

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/wyw14/cry-074/internal/application"
)

func readNotifications(t *testing.T, path string) []notificationRecord {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open journal: %v", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	var records []notificationRecord
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var record notificationRecord
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatalf("unmarshal record: %v", err)
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan journal: %v", err)
	}
	return records
}

func TestNotifierAppendsEachRecord(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notifications.jsonl")
	notifier := &FileNotifier{Path: path}

	sent := []application.Notification{
		{Recipient: "operator-1", Kind: "review_transition", Subject: "专题状态已更新", Body: "专题 review-1 已从 draft 变更为 in_review"},
		{Recipient: "reviewer-1", Kind: "review_transition", Subject: "专题状态已更新", Body: "专题 review-2 已从 in_review 变更为 finalized"},
		{Recipient: "operator-1", Kind: "release_reminder", Subject: "即将发布", Body: "专题 review-1 将于 1 小时后发布"},
	}
	for _, notification := range sent {
		if err := notifier.Notify(context.Background(), notification); err != nil {
			t.Fatalf("notify: %v", err)
		}
	}

	records := readNotifications(t, path)
	if len(records) != len(sent) {
		t.Fatalf("expected %d appended records, got %d", len(sent), len(records))
	}
	for i, record := range records {
		if !reflect.DeepEqual(record.Notification, sent[i]) {
			t.Fatalf("record %d mismatch:\ngot  %#v\nwant %#v", i, record.Notification, sent[i])
		}
		if record.At.IsZero() {
			t.Fatalf("record %d missing timestamp", i)
		}
	}
}

func TestNotifierConcurrentWritesAreIsolated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notifications.jsonl")
	notifier := &FileNotifier{Path: path}

	const workers = 16
	const perWorker = 24
	var wg sync.WaitGroup
	wg.Add(workers)
	for worker := 0; worker < workers; worker++ {
		worker := worker
		go func() {
			defer wg.Done()
			for n := 0; n < perWorker; n++ {
				notification := application.Notification{
					Recipient: "operator-1",
					Kind:      "concurrent",
					Subject:   "并发通知",
					Body:       "worker-burst",
					Metadata:  map[string]any{"worker": worker, "seq": n},
				}
				if err := notifier.Notify(context.Background(), notification); err != nil {
					t.Errorf("notify: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()

	// Every line must be a single complete JSON record — concurrent writes
	// cannot interleave or truncate each other. Read the whole file back as
	// strict newline-delimited JSON.
	records := readNotifications(t, path)
	expected := workers * perWorker
	if len(records) != expected {
		t.Fatalf("expected %d records, got %d (writes were lost or merged)", expected, len(records))
	}
}
