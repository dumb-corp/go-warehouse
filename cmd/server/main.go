package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	jwtmanager "go-warehouse/internal/infra/jwt"
	"go-warehouse/internal/infra/password"
	"go-warehouse/internal/repo/postgres"
	"go-warehouse/internal/service"
	httptransport "go-warehouse/internal/transport/http"
)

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

	store := postgres.New(pool)
	auth := service.NewAuth(store, password.Hasher{}, jwtmanager.New([]byte(jwtSecret)))

	if err = auth.EnsureAdmin(ctx, adminEmail, adminPassword); err != nil {
		log.Printf("create new user: %v", err)
	} else {
		log.Println("admin created")
	}

	mux := httptransport.NewRouter(auth, service.NewRobot(store), service.NewHistory(store), service.NewDashboard(store, store), service.NewImport(store))
	server := &http.Server{
		Addr:              ":3030",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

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
