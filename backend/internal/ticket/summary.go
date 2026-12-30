package ticket

import (
	"context"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DashboardProduct struct {
	Name       string `json:"name"`
	Waiting    int    `json:"waiting"`
	InProgress int    `json:"in_progress"`
}

type DashboardSummary struct {
	Statuses         map[string]int     `json:"statuses"`
	Products         []DashboardProduct `json:"products"`
	UrgentWaiting    int                `json:"urgent_waiting"`
	UrgentInProgress int                `json:"urgent_in_progress"`
}

type dashboardOutput struct{ Body DashboardSummary }

func dashboardSummary(ctx context.Context, db *pgxpool.Pool) (DashboardSummary, error) {
	d := DashboardSummary{Statuses: map[string]int{}, Products: []DashboardProduct{}}

	rows, err := db.Query(ctx,
		`SELECT status, count(*) FROM tickets WHERE deleted_at IS NULL GROUP BY status`)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return d, err
		}
		d.Statuses[status] = n
	}
	if err := rows.Err(); err != nil {
		return d, err
	}

	prows, err := db.Query(ctx,
		`SELECT p.name,
		        count(*) FILTER (WHERE t.status = 'waiting'),
		        count(*) FILTER (WHERE t.status IN ('in_progress', 'reopened'))
		 FROM tickets t JOIN products p ON p.id = t.product_id
		 WHERE t.deleted_at IS NULL
		 GROUP BY p.name`)
	if err != nil {
		return d, err
	}
	defer prows.Close()
	for prows.Next() {
		var p DashboardProduct
		if err := prows.Scan(&p.Name, &p.Waiting, &p.InProgress); err != nil {
			return d, err
		}
		d.Products = append(d.Products, p)
	}
	if err := prows.Err(); err != nil {
		return d, err
	}

	err = db.QueryRow(ctx,
		`SELECT count(*) FILTER (WHERE status = 'waiting'),
		        count(*) FILTER (WHERE status = 'in_progress')
		 FROM tickets WHERE deleted_at IS NULL AND priority = 'urgent'`,
	).Scan(&d.UrgentWaiting, &d.UrgentInProgress)
	return d, err
}

// RegisterSummary memasang hitungan Dashboard (wajib login CS).
func RegisterSummary(api huma.API, db *pgxpool.Pool, logger *slog.Logger) {
	huma.Get(api, "/v1/cs/dashboard", func(ctx context.Context, _ *struct{}) (*dashboardOutput, error) {
		d, err := dashboardSummary(ctx, db)
		if err != nil {
			logger.Error("dashboard summary failed", "error", err)
			return nil, huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
		}
		return &dashboardOutput{Body: d}, nil
	})
}
