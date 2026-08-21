package platform

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wyw14/cry-074/internal/domain"
)

type LocalFileStore struct {
	root         string
	allowedTypes map[string]struct{}
	calendar     func() time.Time
}

func NewLocalFileStore(root string, allowed []string) *LocalFileStore {
	mediaTypes := make(map[string]struct{}, len(allowed))
	for _, item := range allowed {
		if normalized := strings.ToLower(strings.TrimSpace(item)); normalized != "" {
			mediaTypes[normalized] = struct{}{}
		}
	}
	return &LocalFileStore{root: root, allowedTypes: mediaTypes, calendar: time.Now}
}

type uploadReservation struct {
	relative      string
	final         string
	temporary     *os.File
	temporaryPath string
}

func (s *LocalFileStore) Save(ctx context.Context, name, mediaType string, source io.Reader, maxBytes int64) (string, int64, string, error) {
	if err := s.validateUpload(mediaType, maxBytes); err != nil {
		return "", 0, "", err
	}
	reservation, err := s.reserve(name)
	if err != nil {
		return "", 0, "", err
	}
	defer reservation.discard()

	digest := sha256.New()
	limited := &io.LimitedReader{R: source, N: maxBytes + 1}
	if err := ctx.Err(); err != nil {
		return "", 0, "", err
	}
	size, err := io.Copy(io.MultiWriter(reservation.temporary, digest), limited)
	if err != nil {
		return "", 0, "", fmt.Errorf("stage local attachment: %w", err)
	}
	if size > maxBytes {
		return "", 0, "", domain.NewValidationError("UPLOAD_TOO_LARGE", "上传文件超过大小限制")
	}
	if err := reservation.commit(); err != nil {
		return "", 0, "", err
	}
	return reservation.relative, size, hex.EncodeToString(digest.Sum(nil)), nil
}

func (s *LocalFileStore) validateUpload(mediaType string, maxBytes int64) error {
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	if _, allowed := s.allowedTypes[mediaType]; !allowed {
		return domain.NewValidationError("UNSUPPORTED_MEDIA_TYPE", "不支持的上传类型")
	}
	if maxBytes < 1 {
		return domain.NewValidationError("INVALID_UPLOAD_LIMIT", "上传大小限制无效")
	}
	return nil
}

func (s *LocalFileStore) reserve(name string) (uploadReservation, error) {
	baseName := filepath.Base(strings.ReplaceAll(strings.TrimSpace(name), "\\", "/"))
	if baseName == "" || baseName == "." {
		return uploadReservation{}, domain.NewValidationError("INVALID_FILENAME", "文件名无效")
	}
	partition := s.calendar().UTC().Format("2006/01/02")
	relative := filepath.ToSlash(filepath.Join(partition, domain.NewID("asset")+"-"+baseName))
	finalPath, err := s.localPath(relative)
	if err != nil {
		return uploadReservation{}, err
	}
	if err := os.MkdirAll(filepath.Dir(finalPath), 0o750); err != nil {
		return uploadReservation{}, fmt.Errorf("create attachment partition: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(finalPath), ".incoming-*")
	if err != nil {
		return uploadReservation{}, fmt.Errorf("reserve attachment: %w", err)
	}
	return uploadReservation{
		relative: relative, final: finalPath, temporary: temporary, temporaryPath: temporary.Name(),
	}, nil
}

func (reservation *uploadReservation) commit() error {
	if err := reservation.temporary.Sync(); err != nil {
		return fmt.Errorf("sync local attachment: %w", err)
	}
	if err := reservation.temporary.Close(); err != nil {
		return fmt.Errorf("close local attachment: %w", err)
	}
	reservation.temporary = nil
	if err := os.Rename(reservation.temporaryPath, reservation.final); err != nil {
		return fmt.Errorf("publish local attachment: %w", err)
	}
	reservation.temporaryPath = ""
	return nil
}

func (reservation *uploadReservation) discard() {
	if reservation.temporary != nil {
		_ = reservation.temporary.Close()
	}
	if reservation.temporaryPath != "" {
		_ = os.Remove(reservation.temporaryPath)
	}
}

func (s *LocalFileStore) Open(ctx context.Context, relative string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	target, err := s.localPath(relative)
	if err != nil {
		return nil, err
	}
	return os.Open(target)
}

func (s *LocalFileStore) Delete(ctx context.Context, relative string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	target, err := s.localPath(relative)
	if err != nil {
		return err
	}
	err = os.Remove(target)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (s *LocalFileStore) localPath(relative string) (string, error) {
	root, err := filepath.Abs(s.root)
	if err != nil {
		return "", fmt.Errorf("resolve attachment root: %w", err)
	}
	target, err := filepath.Abs(filepath.Join(root, filepath.FromSlash(relative)))
	if err != nil {
		return "", fmt.Errorf("resolve attachment path: %w", err)
	}
	rel, err := filepath.Rel(root, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("%w: unsafe local path", domain.ErrForbidden)
	}
	return target, nil
}
