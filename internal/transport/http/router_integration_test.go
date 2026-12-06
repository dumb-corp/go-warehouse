package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-warehouse/internal/domain"
	"go-warehouse/internal/dto"
	jwtmanager "go-warehouse/internal/infra/jwt"
	"go-warehouse/internal/infra/password"
	"go-warehouse/internal/repo/postgres"
	"go-warehouse/internal/service"
	httptransport "go-warehouse/internal/transport/http"
)

// Each run owns a schema, so integration tests never reset an existing database.
func testDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("warehouse_layers_%d", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	var pool *pgxpool.Pool
	t.Cleanup(func() {
		if pool != nil {
			pool.Close()
		}
		if _, err := admin.Exec(context.Background(), "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Errorf("clean schema: %v", err)
		}
		admin.Close()
	})
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err = pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	sql, err := os.ReadFile("../../../init.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(sql)); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestAPIWithPostgres(t *testing.T) {
	pool := testDatabase(t)
	ctx := context.Background()
	store := postgres.New(pool)
	auth := service.NewAuth(store, password.Hasher{}, jwtmanager.New([]byte("integration-secret")))
	if err := auth.EnsureAdmin(ctx, "admin@example.com", "password"); err != nil {
		t.Fatal(err)
	}
	router := httptransport.NewRouter(auth, service.NewRobot(store), service.NewHistory(store), service.NewDashboard(store, store), service.NewImport(store))
	call := func(method, path, authorization, contentType string, body []byte) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	check := func(rec *httptest.ResponseRecorder, status int, body string) {
		t.Helper()
		if rec.Code != status || (body != "" && rec.Body.String() != body) {
			t.Fatalf("status=%d body=%s, want status=%d body=%q", rec.Code, rec.Body.String(), status, body)
		}
	}
	for _, tt := range []struct {
		body   string
		status int
		want   string
	}{
		{"{", 400, "invaild json\n"}, {"{}", 400, "email and password are required\n"},
		{`{"email":"admin@example.com","password":"wrong"}`, 401, "invalid credentials\n"},
		{`{"email":"missing@example.com","password":"password"}`, 401, "invalid credentials\n"},
	} {
		check(call("POST", "/api/auth/login", "", "", []byte(tt.body)), tt.status, tt.want)
	}
	login := call("POST", "/api/auth/login", "", "", []byte(`{"email":"admin@example.com","password":"password"}`))
	check(login, 200, "")
	var logged dto.LoginResponse
	if err := json.Unmarshal(login.Body.Bytes(), &logged); err != nil {
		t.Fatal(err)
	}
	if logged.User.ID < 1 || logged.User.Name != "admin" || logged.User.Role != "admin" || logged.Token == "" {
		t.Fatalf("login=%+v", logged)
	}
	bearer := "Bearer " + logged.Token
	check(call("GET", "/health", "", "", nil), 200, "Hello, world!")
	check(call("GET", "/api/dashboard/current", "", "", nil), 401, "missing or invalid authorization header\n")
	check(call("GET", "/api/dashboard/current", "Bearer broken", "", nil), 401, "invalid or expired token\n")
	empty := call("GET", "/api/dashboard/current", bearer, "", nil)
	var dashboard dto.DashboardResponse
	if err := json.Unmarshal(empty.Body.Bytes(), &dashboard); err != nil {
		t.Fatal(err)
	}
	if dashboard.Robots == nil || dashboard.RecentScans == nil || dashboard.Statistics.RobotCount != 0 {
		t.Fatalf("empty dashboard=%s", empty.Body.String())
	}
	check(call("GET", "/api/inventory/history?limit=abc", bearer, "", nil), 400, "limit must be 1...200\n")
	check(call("GET", "/api/inventory/history?status=CUSTOM", bearer, "", nil), 400, "invalid status\n")
	check(call("POST", "/api/robots/data", "", "", []byte("{")), 400, "error json data\n")
	robotBody := []byte(`{"robot_id":"RB-1","timestamp":"2000-01-02T03:04:05+03:00","location":{"zone":"A","row":-1,"shelf":2},"battery_level":19.1,"scan_results":[{"product_id":"P1","product_name":"Original","quantity":0,"status":"CUSTOM"}]}`)
	check(call("POST", "/api/robots/data", "Bearer robot_token_other", "", robotBody), 401, "unauthorized\n")
	robotResponse := call("POST", "/api/robots/data", "Bearer robot_token_RB-1", "", robotBody)
	check(robotResponse, 200, "")
	var ack dto.RobotResponse
	if err := json.Unmarshal(robotResponse.Body.Bytes(), &ack); err != nil {
		t.Fatal(err)
	}
	if ack.Status != "received" || !strings.HasPrefix(ack.MessageID, "RB-1-") {
		t.Fatalf("ack=%+v", ack)
	}
	var battery int
	var lastUpdate time.Time
	if err := pool.QueryRow(ctx, "SELECT battery_level, last_update FROM robots WHERE id='RB-1'").Scan(&battery, &lastUpdate); err != nil {
		t.Fatal(err)
	}
	if battery != 20 || time.Since(lastUpdate) > time.Minute {
		t.Fatalf("battery=%d last_update=%v", battery, lastUpdate)
	}
	history := call("GET", "/api/inventory/history?zone=a&from=2000-01-02&to=2000-01-02", bearer, "", nil)
	check(history, 200, "")
	var page dto.HistoryResponse
	if err := json.Unmarshal(history.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].Status != "CUSTOM" || page.Items[0].ScannedAt.UTC().Format(time.RFC3339) != "2000-01-02T00:04:05Z" {
		t.Fatalf("history=%s", history.Body.String())
	}
	// Repeated reports append history while preserving existing product names.
	renamed := bytes.ReplaceAll(robotBody, []byte("Original"), []byte("Renamed"))
	check(call("POST", "/api/robots/data", "Bearer robot_token_RB-1", "", renamed), 200, "")
	var name string
	if err := pool.QueryRow(ctx, "SELECT name FROM products WHERE id='P1'").Scan(&name); err != nil || name != "Original" {
		t.Fatalf("name=%s err=%v", name, err)
	}

	upload := func(data []byte) *httptest.ResponseRecorder {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		part, err := writer.CreateFormFile("file", "inventory.csv")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		return call("POST", "/api/inventory/import", bearer, writer.FormDataContentType(), body.Bytes())
	}
	check(call("POST", "/api/inventory/import", bearer, "", nil), 400, "file is required\n")
	for _, tt := range []struct {
		file                    string
		status, success, failed int
		truncated               bool
	}{
		{"test.csv", 200, 2, 0, false}, {"bom.csv", 200, 2, 0, false}, {"test_broken.csv", 200, 0, 1, false},
		{"bare_quote.csv", 200, 1, 1, false}, {"many_bad.csv", 200, 0, 150, true}, {"header_only.csv", 200, 0, 0, false},
		{"bad_header.csv", 400, 0, 0, false}, {"broken_quote.csv", 400, 0, 0, false}, {"empty.csv", 400, 0, 0, false},
	} {
		t.Run(tt.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("../../../csv_import_tests", tt.file))
			if err != nil {
				t.Fatal(err)
			}
			rec := upload(data)
			check(rec, tt.status, "")
			if tt.status == 200 {
				var result dto.ImportResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				if result.Success != tt.success || result.Failed != tt.failed || result.ErrorsTruncated != tt.truncated || result.Errors == nil || len(result.Errors) > 100 {
					t.Fatalf("import=%s", rec.Body.String())
				}
			}
		})
	}
	oversized := []byte(strings.Repeat("x", 10<<20))
	check(upload(oversized), 413, "file is too large\n")

	// A failure after a successful row must roll back robot updates and all new products/history.
	badReport := domain.RobotReport{Robot: domain.Robot{ID: "RB-1", BatteryLevel: 99, Status: "active", LastUpdate: time.Now(), Location: domain.Location{Zone: "A"}}, ScanResults: []domain.ScanResult{{ID: "ROLLBACK-P", Name: "New"}, {ID: strings.Repeat("x", 51)}}}
	var countBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM inventory_history").Scan(&countBefore); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveReport(ctx, badReport); err == nil {
		t.Fatal("expected report failure")
	}
	if err := pool.QueryRow(ctx, "SELECT battery_level FROM robots WHERE id='RB-1'").Scan(&battery); err != nil || battery != 20 {
		t.Fatalf("rollback battery=%d err=%v", battery, err)
	}
	rows := []domain.InventoryRow{{ProductID: "ROLLBACK-CSV", ProductName: "New", Zone: "A", Date: time.Now()}, {ProductID: "ROLLBACK-CSV2", ProductName: "New", Zone: strings.Repeat("A", 11), Date: time.Now()}}
	if err := store.Import(ctx, rows); err == nil {
		t.Fatal("expected import failure")
	}
	var countAfter, orphans int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM inventory_history").Scan(&countAfter); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM products WHERE id LIKE 'ROLLBACK-%'").Scan(&orphans); err != nil {
		t.Fatal(err)
	}
	if countAfter != countBefore || orphans != 0 {
		t.Fatalf("partial writes: count before=%d after=%d products=%d", countBefore, countAfter, orphans)
	}

	// Startup seeding must not overwrite an existing account's password.
	if err := auth.EnsureAdmin(ctx, "admin@example.com", "replacement"); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Login(ctx, dto.LoginRequest{Email: "admin@example.com", Password: "password"}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "ALTER TABLE users RENAME TO unavailable_users"); err != nil {
		t.Fatal(err)
	}
	rec := call("POST", "/api/auth/login", "", "", []byte(`{"email":"admin@example.com","password":"password"}`))
	check(rec, 500, "db error\n")
}
