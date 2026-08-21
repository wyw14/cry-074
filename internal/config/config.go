package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment       string
	StoreBackend      string
	Address           string
	DatabaseURL       string
	AttachmentRoot    string
	DeliveryRoot      string
	NotificationFile  string
	CallbackFile      string
	RequestTimeout    time.Duration
	ShutdownTimeout   time.Duration
	ReminderInterval  time.Duration
	MaxUploadBytes    int64
	AllowedUploadMIME []string
}

type environmentReader struct {
	lookup func(string) string
	errors []error
}

func (r *environmentReader) text(name, fallback string) string {
	value := strings.TrimSpace(r.lookup(name))
	if value == "" {
		return fallback
	}
	return value
}

func (r *environmentReader) duration(name string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(r.lookup(name))
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed <= 0 {
		r.errors = append(r.errors, fmt.Errorf("%s must be a positive duration", name))
		return fallback
	}
	return parsed
}

func (r *environmentReader) bytes(name string, fallback int64) int64 {
	value := strings.TrimSpace(r.lookup(name))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed <= 0 {
		r.errors = append(r.errors, fmt.Errorf("%s must be a positive integer", name))
		return fallback
	}
	return parsed
}

func Load() (Config, error) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return Config{}, fmt.Errorf("resolve working directory: %w", err)
	}
	reader := environmentReader{lookup: os.Getenv}
	localPath := func(parts ...string) string {
		return filepath.Join(append([]string{workingDirectory, "var"}, parts...)...)
	}
	config := Config{
		Environment:       reader.text("APP_ENV", "development"),
		StoreBackend:      reader.text("STORE_BACKEND", "postgres"),
		Address:           reader.text("HTTP_ADDRESS", ":8080"),
		DatabaseURL:       reader.text("DATABASE_URL", "postgres://cry074:cry074@localhost:5432/cry074?sslmode=disable"),
		AttachmentRoot:    reader.text("ATTACHMENT_ROOT", localPath("attachments")),
		DeliveryRoot:      reader.text("DELIVERY_ROOT", localPath("deliveries")),
		NotificationFile:  reader.text("NOTIFICATION_FILE", localPath("notifications.jsonl")),
		CallbackFile:      reader.text("CALLBACK_FILE", localPath("callbacks.jsonl")),
		RequestTimeout:    reader.duration("REQUEST_TIMEOUT", 8*time.Second),
		ShutdownTimeout:   reader.duration("SHUTDOWN_TIMEOUT", 12*time.Second),
		ReminderInterval:  reader.duration("REMINDER_INTERVAL", time.Minute),
		MaxUploadBytes:    reader.bytes("MAX_UPLOAD_BYTES", 20*1024*1024),
		AllowedUploadMIME: commaList(reader.text("ALLOWED_UPLOAD_MIME", "image/png,image/jpeg,image/webp,application/zip")),
	}
	if err := errors.Join(reader.errors...); err != nil {
		return Config{}, err
	}
	if err := prepareLocalStorage(config); err != nil {
		return Config{}, err
	}
	return config, nil
}

func prepareLocalStorage(config Config) error {
	directories := map[string]string{
		"attachments":   config.AttachmentRoot,
		"deliveries":    config.DeliveryRoot,
		"notifications": filepath.Dir(config.NotificationFile),
		"callbacks":     filepath.Dir(config.CallbackFile),
	}
	for purpose, directory := range directories {
		if err := os.MkdirAll(directory, 0o750); err != nil {
			return fmt.Errorf("prepare %s directory %s: %w", purpose, directory, err)
		}
	}
	return nil
}

func commaList(value string) []string {
	seen := make(map[string]struct{})
	for _, candidate := range strings.Split(value, ",") {
		if clean := strings.TrimSpace(candidate); clean != "" {
			seen[clean] = struct{}{}
		}
	}
	result := make([]string, 0, len(seen))
	for candidate := range seen {
		result = append(result, candidate)
	}
	return result
}
