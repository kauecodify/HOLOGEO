package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"hologeo/internal/orbit"
	"hologeo/internal/server"
	"hologeo/internal/simulator"
	"hologeo/internal/store"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var repository store.Store
	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		postgres, err := store.NewPostgres(ctx, databaseURL)
		if err != nil {
			slog.Error("postgres unavailable", "error", err)
			os.Exit(1)
		}
		repository = postgres
		defer repository.Close()
	} else {
		repository = store.NewMemory()
		defer repository.Close()
	}

	engine, err := orbit.NewEngine(orbit.MockTLEEntries())
	if err != nil {
		slog.Error("orbital engine initialization failed", "error", err)
		os.Exit(1)
	}
	simulated, err := simulator.New(repository, engine)
	if err != nil {
		slog.Error("simulator initialization failed", "error", err)
		os.Exit(1)
	}
	laserEnabled := environmentBool("MOCK_LASER_ENABLE", false)
	safety := server.NewSafety(laserEnabled)
	app := server.New(repository, simulated, safety, server.ResolveWebDir(os.Getenv("HOLOGEO_WEB_DIR")))

	go simulated.Run(ctx)
	go app.RunSnapshots(ctx)

	address := os.Getenv("HOLOGEO_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	httpServer := &http.Server{
		Addr:              address,
		Handler:           app.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      0,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		slog.Info("hologeo listening", "address", address, "web_dir", server.ResolveWebDir(os.Getenv("HOLOGEO_WEB_DIR")))
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http server failed", "error", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownContext); err != nil {
		slog.Error("http shutdown failed", "error", err)
	}
}

func environmentBool(key string, fallback bool) bool {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
