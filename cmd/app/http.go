package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"doublestar/financial/config"
)

func Run() error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}

	appContainer, cleanup, err := InitApp(cfg)
	if err != nil {
		return err
	}
	defer cleanup()

	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	g := appContainer.FinancialSrv.StartWorkers(ctx)
	appContainer.QueueConsumer.Start(ctx)

	go func() {
		appContainer.Logger.Info("Fiber API server started",
			"port", cfg.FiberPort)
		if err := appContainer.FiberApp.Listen(":" + itoa(cfg.FiberPort)); err != nil {
			appContainer.Logger.Error("fiber listen error", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	appContainer.Logger.Info("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := appContainer.FiberApp.ShutdownWithContext(shutdownCtx); err != nil {
		appContainer.Logger.Error("fiber server shutdown error", "error", err)
	}

	done := make(chan struct{})
	go func() {
		if err := g.Wait(); err != nil {
			appContainer.Logger.Error("worker error", "error", err)
		}
		close(done)
	}()
	select {
	case <-done:
		appContainer.Logger.Info("workers shut down gracefully")
	case <-shutdownCtx.Done():
		appContainer.Logger.Warn("workers shutdown timed out")
	}

	return nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
