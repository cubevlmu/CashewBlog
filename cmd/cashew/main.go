package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/core"
	"github.com/cubevlmu/CashewBlog/internal/handler"
	"github.com/cubevlmu/CashewBlog/internal/service"
)

var Version = "0.2.0-go"

func main() {
	opts := config.ResolveRuntimeOptions(Version)
	logCfg := core.DefaultLogConfig(filepath.Join(opts.DataDirectory, "logs"))
	core.InitLogger(logCfg)
	defer core.Sync()

	app, err := handler.BuildRouter(opts)
	if err != nil {
		core.LogError("failed to initialize application: %v", err)
		core.Sync()
		os.Exit(1)
	}
	defer app.DB.Close()

	workerCtx, stopWorkers := context.WithCancel(context.Background())
	defer stopWorkers()
	if opts.BackgroundJobs {
		go service.StartMaintenanceWorker(workerCtx, app.DB, app.Analytics)
	}

	srv := &http.Server{
		Addr:              opts.ListenAddr,
		Handler:           app.Handler,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		core.LogInfo("CashewBlog Go server %s listening on %s (data dir: %s)", opts.Version, opts.ListenAddr, app.Store.DataDirectory())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	parentDeadCh := make(chan struct{}, 1)
	if ppidStr := os.Getenv("CASHEWBLOG_PARENT_PID"); ppidStr != "" {
		if ppid, err := strconv.Atoi(ppidStr); err == nil && ppid > 1 {
			go func() {
				ticker := time.NewTicker(500 * time.Millisecond)
				defer ticker.Stop()
				for {
					select {
					case <-workerCtx.Done():
						return
					case <-ticker.C:
						if os.Getppid() != ppid {
							select {
							case parentDeadCh <- struct{}{}:
							default:
							}
							return
						}
					}
				}
			}()
		}
	}

	select {
	case err := <-errCh:
		core.LogError("server error: %v", err)
		core.Sync()
		os.Exit(1)
	case sig := <-sigCh:
		core.LogInfo("received signal %s, shutting down...", sig)
	case <-parentDeadCh:
		core.LogInfo("parent dev runner exited, shutting down...")
	}

	stopWorkers()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		core.LogWarn("graceful shutdown error: %v", err)
	}
}
