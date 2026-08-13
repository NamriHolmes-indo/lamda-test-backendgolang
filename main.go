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

	"lamda-backend/internal"
	"lamda-backend/internal/config"
	"lamda-backend/internal/dao"
	"lamda-backend/internal/service"
	"lamda-backend/umume"
	umlog "lamda-backend/umume/log"
)

// @title           Lamda Backend API
// @version         1.0
// @description     REST API sistem data mahasiswa & jurusan (Technical Test Lamda).
// @host            localhost:8080
// @BasePath        /api/v1
func main() {
	cfg := config.Load()
	umlog.Setup(cfg.LogDir)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := umume.NewDB(ctx, cfg.DBURL)
	if err != nil {
		slog.Error("gagal konek database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	mhsSvc := service.NewMahasiswa(dao.NewMahasiswa(pool))
	jurSvc := service.NewJurusan(dao.NewJurusan(pool))

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: internal.NewRouter(mhsSvc, jurSvc, cfg.CORSOrigin),
	}

	go func() {
		slog.Info("server start", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	slog.Info("server berhenti dengan graceful")
}