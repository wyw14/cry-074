package service_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-074/internal/platform"
	"github.com/wyw14/cry-074/internal/service"
)

func TestAssetRegisterStoresAuthorizedLocalFile(t *testing.T) {
	env := newTestEnvironment()
	files := platform.NewLocalFileStore(t.TempDir(), []string{"image/png"})
	assets := service.NewAssetService(env.store, files, env.clock, 1024)
	asset, err := assets.Register(context.Background(), operation(operator(), "upload-asset"), service.RegisterAssetInput{
		Name: "hero.png", MediaType: "image/png", AuthorizedFrom: env.clock.Now().Add(-time.Hour), AuthorizedTo: env.clock.Now().Add(30 * 24 * time.Hour),
		UsageScopes: []string{"web"}, Reader: bytes.NewBufferString("fake png bytes"),
	})
	if err != nil {
		t.Fatalf("register asset: %v", err)
	}
	if asset.Revision != 1 || asset.LocalPath == "" || asset.Checksum == "" || asset.SizeBytes == 0 {
		t.Fatalf("unexpected asset: %#v", asset)
	}
}

func TestAssetRegisterRejectsUnsupportedMediaType(t *testing.T) {
	env := newTestEnvironment()
	files := platform.NewLocalFileStore(t.TempDir(), []string{"image/png"})
	assets := service.NewAssetService(env.store, files, env.clock, 1024)
	_, err := assets.Register(context.Background(), operation(operator(), "upload-asset"), service.RegisterAssetInput{
		Name: "script.html", MediaType: "text/html", AuthorizedFrom: env.clock.Now(), AuthorizedTo: env.clock.Now().Add(time.Hour),
		UsageScopes: []string{"web"}, Reader: bytes.NewBufferString("<script></script>"),
	})
	if err == nil {
		t.Fatal("expected unsupported media type")
	}
}
