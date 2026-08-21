package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/wyw14/cry-074/internal/application"
	"github.com/wyw14/cry-074/internal/config"
	"github.com/wyw14/cry-074/internal/platform"
	"github.com/wyw14/cry-074/internal/repository/memory"
	"github.com/wyw14/cry-074/internal/repository/postgres"
	"github.com/wyw14/cry-074/internal/service"
	httptransport "github.com/wyw14/cry-074/internal/transport/http"
	"go.uber.org/zap"
)

func main() {
	os.Exit(execute(os.Stderr))
}

func execute(stderr io.Writer) int {
	if err := launchProductionDesk(); err == nil {
		return 0
	} else {
		fmt.Fprintf(stderr, "专题生产服务退出: %v\n", err)
		return 1
	}
}

type productionProgram struct {
	server            *http.Server
	dashboard         *service.DashboardService
	reminderFrequency time.Duration
	shutdownWindow    time.Duration
	logger            *zap.Logger
}

func launchProductionDesk() error {
	settings, err := config.Load()
	if err != nil {
		return err
	}
	logger, err := loggerFor(settings.Environment)
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
	}
	defer logger.Sync()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	store, ready, closeStore, err := connectRepository(ctx, settings)
	if err != nil {
		return err
	}
	defer closeStore()
	program := assembleProgram(settings, logger, store, ready)
	return program.serve(ctx)
}

func assembleProgram(settings config.Config, logger *zap.Logger, store application.Store, readiness func() error) productionProgram {
	timeline := platform.NewUTCSequence()
	checksum := platform.SHA256Checksummer{}
	notifier := &platform.FileNotifier{Path: settings.NotificationFile}

	services := httptransport.Dependencies{
		Campaigns: service.NewCampaignService(store, timeline),
		Templates: service.NewTemplateService(store, timeline),
		Content:   service.NewContentService(store, timeline),
		Copy:      service.NewCopyService(store, timeline),
		Reviews:   service.NewReviewService(store, timeline, checksum, notifier),
		Exports: service.NewExportService(
			store,
			timeline,
			platform.LocalPackageWriter{Root: settings.DeliveryRoot},
			&platform.FileCallbackOutbox{Path: settings.CallbackFile},
		),
		Assets: service.NewAssetService(
			store,
			platform.NewLocalFileStore(settings.AttachmentRoot, settings.AllowedUploadMIME),
			timeline,
			settings.MaxUploadBytes,
		),
		Versions:  service.NewVersionService(store, timeline, checksum),
		Dashboard: service.NewDashboardService(store, timeline, notifier),
		Readiness: readiness,
	}
	api := httptransport.NewAPI(services)
	server := &http.Server{
		Addr:              settings.Address,
		Handler:           httptransport.NewRouter(api, logger, settings.RequestTimeout),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       settings.RequestTimeout + time.Second,
		WriteTimeout:      settings.RequestTimeout + 2*time.Second,
		IdleTimeout:       45 * time.Second,
	}
	return productionProgram{
		server:            server,
		dashboard:         services.Dashboard,
		reminderFrequency: settings.ReminderInterval,
		shutdownWindow:    settings.ShutdownTimeout,
		logger:            logger,
	}
}

func (program productionProgram) serve(ctx context.Context) error {
	workerStopped := make(chan struct{})
	go program.reminderLoop(ctx, workerStopped)
	listenerStopped := make(chan error, 1)
	go func() {
		program.logger.Info("campaign production server listening", zap.String("address", program.server.Addr))
		listenerStopped <- program.server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		program.logger.Info("campaign production shutdown requested")
	case err := <-listenerStopped:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
	}
	shutdown, cancel := context.WithTimeout(context.Background(), program.shutdownWindow)
	defer cancel()
	if err := program.server.Shutdown(shutdown); err != nil {
		return fmt.Errorf("stop HTTP server: %w", err)
	}
	select {
	case <-workerStopped:
		return nil
	case <-shutdown.Done():
		return shutdown.Err()
	}
}

func (program productionProgram) reminderLoop(ctx context.Context, stopped chan<- struct{}) {
	defer close(stopped)
	ticker := time.NewTicker(program.reminderFrequency)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			count, err := program.dashboard.DispatchDueReminders(ctx)
			if err != nil && !errors.Is(err, context.Canceled) {
				program.logger.Error("dispatch publication reminders", zap.Error(err))
			} else if count != 0 {
				program.logger.Info("publication reminders dispatched", zap.Int("count", count))
			}
		}
	}
}

func connectRepository(ctx context.Context, settings config.Config) (application.Store, func() error, func(), error) {
	backend := strings.ToLower(strings.TrimSpace(settings.StoreBackend))
	if backend == "memory" {
		store := memory.NewStore()
		return store, func() error { return nil }, func() {}, nil
	}
	if backend != "postgres" {
		return nil, nil, nil, fmt.Errorf("unsupported STORE_BACKEND %q", settings.StoreBackend)
	}
	store, err := postgres.Open(ctx, settings.DatabaseURL)
	if err != nil {
		return nil, nil, nil, err
	}
	return store, store.Ping, store.Close, nil
}

func loggerFor(environment string) (*zap.Logger, error) {
	if strings.EqualFold(environment, "production") {
		return zap.NewProduction()
	}
	return zap.NewDevelopment()
}
