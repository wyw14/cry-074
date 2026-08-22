package platform

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wyw14/cry-074/internal/application"
)

type FileNotifier struct {
	Path string
	mu   sync.Mutex
}

type notificationRecord struct {
	At           time.Time                `json:"at"`
	Notification application.Notification `json:"notification"`
}

func newNotificationRecord(notification application.Notification, at time.Time) notificationRecord {
	return notificationRecord{At: at.UTC(), Notification: notification}
}

func encodeNotification(record notificationRecord) ([]byte, error) {
	payload, err := json.Marshal(record)
	if err != nil {
		return nil, fmt.Errorf("marshal notification: %w", err)
	}
	return append(payload, '\n'), nil
}

type notificationJournal struct {
	file *os.File
	buf  *bufio.Writer
}

func openNotificationJournal(path string) (*notificationJournal, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	// O_APPEND keeps the file open in append mode so each successful send appends
	// a complete record instead of truncating prior ones. Combined with the
	// notifier mutex, the per-process writes are serialized and each JSON record
	// lands intact at the end of the file without corrupting neighbouring lines.
	// O_APPEND keeps the file open in append mode so each successful send appends
	// a complete record instead of truncating prior ones. Combined with the
	// notifier mutex, the per-process writes are serialized and each JSON record
	// lands intact at the end of the file without corrupting neighbouring lines.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return nil, err
	}
	return &notificationJournal{file: file, buf: bufio.NewWriter(file)}, nil
}

func (journal *notificationJournal) write(payload []byte) error {
	if _, err := journal.buf.Write(payload); err != nil {
		return err
	}
	return journal.buf.Flush()
}

func (journal *notificationJournal) close() error {
	if journal.file == nil {
		return nil
	}
	err := journal.file.Close()
	journal.file = nil
	return err
}

func (journal *notificationJournal) abort() {
	if journal.file != nil {
		_ = journal.file.Close()
		journal.file = nil
	}
}

func (n *FileNotifier) Notify(ctx context.Context, notification application.Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	payload, err := encodeNotification(newNotificationRecord(notification, time.Now()))
	if err != nil {
		return err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	journal, err := openNotificationJournal(n.Path)
	if err != nil {
		return err
	}
	if err := journal.write(payload); err != nil {
		journal.abort()
		return err
	}
	return journal.close()
}
