package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/user/gomarket/internal/auth"
	"github.com/user/gomarket/internal/catalog"
	"github.com/user/gomarket/internal/db"
	"github.com/user/gomarket/internal/order"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dsn := os.Getenv("DATABASE_URL")

	// Dependencies
	var catalogStore catalog.Store
	var authStore auth.Store
	var orderSvc *order.Service

	if dsn != "" {
		postgres, err := db.NewPostgres(dsn)
		if err != nil {
			slog.Error("database connection failed", "error", err)
			os.Exit(1)
		}
		catalogStore = catalog.NewPostgresStore(postgres)
		authStore = auth.NewPostgresStore(postgres)
		orderSvc = order.NewService(postgres, catalogStore)
		slog.Info("using postgres storage")
	} else {
		slog.Error("DATABASE_URL must be set for production functionality")
		os.Exit(1)
	}

	authSvc := auth.NewService(authStore)
	authHandler := auth.NewHandler(authSvc)
	catalogHandler := catalog.NewHandler(catalogStore)
	orderHandler := order.NewHandler(orderSvc)

	mux := http.NewServeMux()

	// Public
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})
	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)
	mux.HandleFunc("GET /products", catalogHandler.List)
	mux.HandleFunc("GET /products/{id}", catalogHandler.Get)

	// Protected: Orders
	mux.Handle("POST /orders", auth.Middleware(http.HandlerFunc(orderHandler.PlaceOrder)))

	// Protected: Admin Catalog
	adminOnly := auth.Middleware(auth.RequireRole("admin")(http.HandlerFunc(catalogHandler.Create)))
	mux.Handle("POST /products", adminOnly)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("starting server", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop

	slog.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown failed", "error", err)
	}
	slog.Info("server stopped")
}