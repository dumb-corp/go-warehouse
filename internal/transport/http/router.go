package http

import (
	"fmt"
	"net/http"

	"go-warehouse/internal/service"
	"go-warehouse/internal/transport/http/handler"
	"go-warehouse/internal/transport/http/middleware"
)

func NewRouter(auth service.Auth, robots service.RobotIngest, history service.History, dashboard service.Dashboard, inventory service.InventoryImport) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, "Hello, world!") })
	mux.Handle("POST /api/inventory/import", middleware.UserAuth(auth, handler.Import(inventory)))
	mux.Handle("GET /api/inventory/history", middleware.UserAuth(auth, handler.History(history)))
	mux.HandleFunc("POST /api/robots/data", handler.Robots(robots))
	mux.Handle("GET /api/dashboard/current", middleware.UserAuth(auth, handler.Dashboard(dashboard)))
	mux.HandleFunc("POST /api/auth/login", handler.Login(auth))
	return mux
}
