package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"flystack-backend-go/internal/config"
	"flystack-backend-go/internal/database"
	"flystack-backend-go/internal/server"
)

func main() {
	cfg := config.Load()

	// Подключение к PostgreSQL и прогон миграций до старта HTTP-сервера.
	pool, err := database.NewPool(context.Background(), cfg.DB.DSN())
	if err != nil {
		log.Fatalf("database connect: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(cfg.DB.URL()); err != nil {
		log.Fatalf("migrations: %v", err)
	}
	log.Println("migrations applied")

	router := server.NewRouter(cfg, pool)

	srv := &http.Server{
		Addr:              ":" + cfg.App.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Запускаем сервер в фоне, чтобы основной поток мог ждать сигнал завершения.
	go func() {
		log.Printf("flystack api listening on :%s (env=%s)", cfg.App.Port, cfg.App.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown по Ctrl+C / SIGTERM.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("server stopped")
}
