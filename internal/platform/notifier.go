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

func (n *FileNotifier) Notify(ctx context.Context, notification application.Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	record := struct {
		At           time.Time                `json:"at"`
		Notification application.Notification `json:"notification"`
	}{At: time.Now().UTC(), Notification: notification}
	payload, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("marshal notification: %w", err)
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(n.Path), 0o750); err != nil {
		return err
	}
	file, err := os.OpenFile(n.Path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	writer := bufio.NewWriter(file)
	if _, err := writer.Write(append(payload, '\n')); err != nil {
		_ = file.Close()
		return err
	}
	if err := writer.Flush(); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}
