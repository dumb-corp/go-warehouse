package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newUser(ctx context.Context, pool *pgxpool.Pool, password, email string) error {
	name := "admin"
	password_hash, err := generateHashFromPassword(password)
	if err != nil {
		return fmt.Errorf("generate hash for user: %w", err)
	}
	role := "admin"

	if _, err = pool.Exec(ctx, `
		INSERT INTO users (email, password_hash, name, role)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO NOTHING;`, email, password_hash, name, role); err != nil {
		return fmt.Errorf("insert new user into db: %w", err)
	}

	return nil
}

func main() {
	ctx := context.Background()

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if adminPassword == "" {
		log.Fatal("ADMIN_PASSWORD is required")
	}

	adminEmail := os.Getenv("ADMIN_EMAIL")
	if adminEmail == "" {
		log.Fatal("ADMIN_EMAIL is required")
	}

	conUrl := url.URL{
		Scheme: "postgres",
		User: url.UserPassword(
			os.Getenv("POSTGRES_USER"),
			os.Getenv("POSTGRES_PASSWORD"),
		),
		Host: net.JoinHostPort(os.Getenv("POSTGRES_HOST"), "5432"),
		Path: "/" + os.Getenv("POSTGRES_DB"),
	}
	pool, err := pgxpool.New(ctx, conUrl.String())
	if err != nil {
		log.Fatalf("Unable to connect database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Ping database error: %v", err)
	} else {
		log.Println("database connected successfully")
	}

	if err = newUser(ctx, pool, adminPassword, adminEmail); err != nil {
		log.Printf("create new user: %v", err)
	} else {
		log.Println("admin created")
	}

	mux := http.NewServeMux()
	server := &http.Server{
		Addr:              ":3030",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, world!")
	})
	// Загрузка CSV
	mux.Handle("POST /api/inventory/import",
		authMiddleware([]byte(jwtSecret), http.HandlerFunc(importHandler(pool))))
	// Исторические данные
	mux.Handle("GET /api/inventory/history",
		authMiddleware([]byte(jwtSecret), http.HandlerFunc(historyHandler(pool))))
	// Получение данных от робота
	mux.HandleFunc("POST /api/robots/data", robotsDataHandler(pool))
	// Получение текущего состояния
	mux.Handle("GET /api/dashboard/current",
		authMiddleware([]byte(jwtSecret), http.HandlerFunc(dashboardCurrentHandler(pool))))
	// Авторизация
	mux.HandleFunc("POST /api/auth/login", loginHandler(pool, jwtSecret))

	signCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Println("Server starting on :3030.")
		if err := server.ListenAndServe(); err != nil {
			errCh <- err
		}
	}()

	select {
	case <-signCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown server: %v", err)
		}

		log.Print("server stopped")

	case err = <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}
}
