package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hoopagate/internal/age"
	"hoopagate/internal/config"
	"hoopagate/internal/domain"
	"hoopagate/internal/engine"
	"hoopagate/internal/examples"
	"hoopagate/internal/httpapi"
	"hoopagate/internal/web"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	registry, err := domain.LoadDir(cfg.DomainsDir)
	if err != nil {
		return err
	}

	for _, d := range registry.All() {
		slog.Info("граф подключён", "graph", d.Graph, "vertices", len(d.Labels()), "edges", len(d.EdgeLabels()))
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	executor, err := age.NewExecutor(ctx, cfg.DatabaseURL, age.Options{
		PoolSize:         cfg.PoolSize,
		StatementTimeout: cfg.QueryTimeout + 5*time.Second,
	})
	if err != nil {
		return err
	}

	defer executor.Close()

	if err := verifyDomains(ctx, registry, executor); err != nil {
		return err
	}

	core := engine.New(registry, executor, engine.Options{MaxRows: cfg.MaxRows, Timeout: cfg.QueryTimeout})

	set := examples.Load(cfg.ExamplesDir, registry, core)

	for graph, list := range set {
		slog.Info("примеры загружены", "graph", graph, "count", len(list))
	}

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.NewHandler(core, registry, set, web.Static),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      cfg.QueryTimeout + 15*time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	failed := make(chan error, 1)

	go func() { failed <- server.ListenAndServe() }()

	slog.Info("сервис запущен", "addr", cfg.Addr)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	slog.Info("остановка")

	shutdown, cancel := context.WithTimeout(context.Background(), cfg.QueryTimeout+10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
