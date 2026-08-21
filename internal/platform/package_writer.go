package platform

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/domain"
)

type LocalPackageWriter struct{ Root string }

func (w LocalPackageWriter) Write(ctx context.Context, task domain.ExportTask, files []application.PackageFile) (string, string, error) {
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	root, err := filepath.Abs(w.Root)
	if err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(root, 0o750); err != nil {
		return "", "", err
	}
	ordered := append([]application.PackageFile(nil), files...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Path < ordered[j].Path })
	target := filepath.Join(root, task.ID+".zip")
	tmp, err := os.CreateTemp(root, ".package-*.zip")
	if err != nil {
		return "", "", err
	}
	tmpName := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}()
	archive := zip.NewWriter(tmp)
	for _, file := range ordered {
		if err := ctx.Err(); err != nil {
			_ = archive.Close()
			return "", "", err
		}
		clean := filepath.ToSlash(filepath.Clean(file.Path))
		if clean == "." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
			_ = archive.Close()
			return "", "", fmt.Errorf("%w: unsafe package path %s", domain.ErrForbidden, file.Path)
		}
		entry, err := archive.Create(clean)
		if err != nil {
			_ = archive.Close()
			return "", "", err
		}
		if _, err := entry.Write(file.Content); err != nil {
			_ = archive.Close()
			return "", "", err
		}
	}
	if err := archive.Close(); err != nil {
		return "", "", err
	}
	if err := tmp.Sync(); err != nil {
		return "", "", err
	}
	if err := tmp.Close(); err != nil {
		return "", "", err
	}
	data, err := os.ReadFile(tmpName)
	if err != nil {
		return "", "", err
	}
	digest := sha256.Sum256(data)
	if err := os.Rename(tmpName, target); err != nil {
		return "", "", err
	}
	return target, hex.EncodeToString(digest[:]), nil
}
