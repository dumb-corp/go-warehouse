package postgres

import (
	"context"
	"fmt"
	"math"

	"go-warehouse/internal/domain"
)

func (r *Repository) SaveReport(ctx context.Context, report domain.RobotReport) error {
	robot := report.Robot
	batteryLevel := int(math.Ceil(float64(robot.BatteryLevel)))
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("create transaction error: %w", err)
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `
			INSERT INTO robots (id, status, battery_level, last_update, current_zone, current_row, current_shelf)
			VALUES ($1, $2, $3, NOW(), $4, $5, $6)
			ON CONFLICT (id) DO UPDATE SET
				status = EXCLUDED.status,
				battery_level = EXCLUDED.battery_level,
				last_update = EXCLUDED.last_update,
				current_zone = EXCLUDED.current_zone,
				current_row = EXCLUDED.current_row,
				current_shelf = EXCLUDED.current_shelf`,
		robot.ID, robot.Status, batteryLevel, robot.Location.Zone, robot.Location.Row, robot.Location.Shelf)

	if err != nil {
		return fmt.Errorf("robot insert error: %w", err)
	}
	for _, s := range report.ScanResults {
		_, err = tx.Exec(ctx, `INSERT INTO products (id, name) VALUES ($1, $2)
   ON CONFLICT (id) DO NOTHING`, s.ID, s.Name)
		if err != nil {
			return fmt.Errorf("product insert error: %w", err)
		}
		_, err = tx.Exec(ctx, `
   INSERT INTO inventory_history
   (robot_id, product_id, quantity, zone, row_number, shelf_number, status, scanned_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			robot.ID, s.ID, s.Quantity, robot.Location.Zone, robot.Location.Row, robot.Location.Shelf, s.Status, robot.LastUpdate)
		if err != nil {
			return fmt.Errorf("inventory_history insert error: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction error: %w", err)
	}
	return nil
}

func (r *Repository) ListRobots(ctx context.Context) ([]domain.Robot, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, battery_level, last_update, current_zone, current_row, current_shelf
   FROM robots`)
	if err != nil {
		return nil, fmt.Errorf("dashboard select error: %w", err)
	}
	defer rows.Close()
	robots := []domain.Robot{}
	for rows.Next() {
		var robot domain.Robot
		if err := rows.Scan(&robot.ID, &robot.BatteryLevel, &robot.LastUpdate,
			&robot.Location.Zone, &robot.Location.Row, &robot.Location.Shelf); err != nil {
			return nil, fmt.Errorf("robot scan error: %w", err)
		}
		robots = append(robots, robot)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("interating robots error: %w", err)
	}
	return robots, nil
}
