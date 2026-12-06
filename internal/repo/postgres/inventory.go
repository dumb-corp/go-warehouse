package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"go-warehouse/internal/domain"
	"go-warehouse/internal/dto"
)

func historyWhere(f dto.HistoryFilter) (string, []any) {
	conds := []string{}
	args := []any{}

	if len(f.Zones) > 0 {
		args = append(args, f.Zones)
		conds = append(conds, fmt.Sprintf("h.zone = ANY($%d)", len(args)))
	}

	if len(f.Statuses) > 0 {
		args = append(args, f.Statuses)
		conds = append(conds, fmt.Sprintf("h.status = ANY($%d)", len(args)))
	}

	if f.From != nil {
		args = append(args, *f.From)
		conds = append(conds, fmt.Sprintf("h.scanned_at >= $%d", len(args)))
	}

	if f.To != nil {
		args = append(args, f.To.AddDate(0, 0, 1))
		conds = append(conds, fmt.Sprintf("h.scanned_at < $%d", len(args)))
	}

	if len(conds) == 0 {
		return "", args
	}

	return " WHERE " + strings.Join(conds, " AND "), args
}

func scanInventory(rows pgx.Rows) ([]domain.Scan, error) {
	items := []domain.Scan{}
	for rows.Next() {
		var s domain.Scan
		if err := rows.Scan(&s.RobotID, &s.ProductID, &s.Name, &s.Quantity, &s.Zone, &s.Status, &s.ScannedAt); err != nil {
			return nil, err
		}
		items = append(items, s)
	}
	return items, rows.Err()
}

func (r *Repository) History(ctx context.Context, filter dto.HistoryFilter, page dto.Pagination) ([]domain.Scan, int, error) {
	where, args := historyWhere(filter)
	itemsQuery := fmt.Sprintf(`SELECT COALESCE(h.robot_id, 'csv-import'), h.product_id, p.name, h.quantity, h.zone, COALESCE(h.status, ''), h.scanned_at
  FROM inventory_history h JOIN products p ON p.id = h.product_id %s ORDER BY h.scanned_at DESC, h.id DESC LIMIT %d OFFSET %d`, where, page.Limit, page.Offset)
	rows, err := r.pool.Query(ctx, itemsQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("history query: %w", err)
	}
	defer rows.Close()
	items, err := scanInventory(rows)
	if err != nil {
		return nil, 0, fmt.Errorf("history scan error: %w", err)
	}
	totalCountQuery := `SELECT COUNT(*) FROM inventory_history h JOIN products p ON p.id = h.product_id ` + where
	var total int
	if err := r.pool.QueryRow(ctx, totalCountQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count filtered items error: %w", err)
	}
	return items, total, nil
}

func (r *Repository) RecentScans(ctx context.Context) ([]domain.Scan, error) {
	rows, err := r.pool.Query(ctx, `SELECT COALESCE(h.robot_id, 'csv-import'), h.product_id, p.name, h.quantity, h.zone, COALESCE(h.status, ''), h.scanned_at
  FROM inventory_history h JOIN products p ON p.id = h.product_id ORDER BY h.scanned_at DESC LIMIT 20`)
	if err != nil {
		return nil, fmt.Errorf("dashboard select error: %w", err)
	}
	defer rows.Close()
	items, err := scanInventory(rows)
	if err != nil {
		return nil, fmt.Errorf("current scan error: %w", err)
	}
	return items, nil
}

func (r *Repository) CountToday(ctx context.Context) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM inventory_history WHERE scanned_at >= CURRENT_DATE`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count scans error: %w", err)
	}
	return count, nil
}

func (r *Repository) Import(ctx context.Context, records []domain.InventoryRow) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("create transaction error: %w", err)
	}
	defer tx.Rollback(ctx)
	for _, row := range records {
		_, err = tx.Exec(ctx, `INSERT INTO products (id, name) VALUES ($1, $2)
   ON CONFLICT (id) DO NOTHING`, row.ProductID, row.ProductName)
		if err != nil {
			return fmt.Errorf("import csv: product insert: %w", err)
		}
		_, err = tx.Exec(ctx, `
   INSERT INTO inventory_history
   (product_id, quantity, row_number, shelf_number, zone, scanned_at) VALUES ($1, $2, $3, $4, $5, $6)`,
			row.ProductID, row.Quantity, row.Row, row.Shelf, row.Zone, row.Date)
		if err != nil {
			return fmt.Errorf("import csv: inventory_history insert: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction error: %w", err)
	}
	return nil
}
