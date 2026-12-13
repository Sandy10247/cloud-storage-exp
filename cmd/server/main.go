package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cloud-storage-exp/internal/config"
	"cloud-storage-exp/internal/server"
	"cloud-storage-exp/internal/storage"
)

func main() {

	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, cfgErr := config.Load()
	if cfgErr != nil {
		// log error and exit
		log.Error("load config", "err", cfgErr)
		os.Exit(1)
	}

	store, err := storage.New(cfg.StorageDir)
	if err != nil {
		log.Error("open storage", "dir", cfg.StorageDir, "err", err)
		os.Exit(1)
	}

	srv := server.New(cfg, store, log)

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr, "storage", store.Root(), "version", cfg.Version)
		errCh <- srv.ListenAndServe()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server stopped", "err", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Error("shutdown", "err", err)
			os.Exit(1)
		}
	}
}
