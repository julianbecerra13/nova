package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Lead struct {
	ID          int64     `json:"id"`
	Source      string    `json:"source"`
	CompanyID   *int64    `json:"company_id,omitempty"`
	Name        string    `json:"name"`
	CompanyName string    `json:"company_name"`
	Email       string    `json:"email"`
	Phone       string    `json:"phone"`
	ServiceID   string    `json:"service_id"`
	Budget      string    `json:"budget"`
	Deadline    string    `json:"deadline"`
	Message     string    `json:"message"`
	Status      string    `json:"status"`
	Notes       string    `json:"notes"`
	ReceivedAt  time.Time `json:"received_at"`
}

func InsertLead(ctx context.Context, pool *pgxpool.Pool, l Lead) (int64, error) {
	var id int64
	err := pool.QueryRow(ctx, `
		INSERT INTO leads (source, company_id, name, company_name, email, phone, service_id, budget, deadline, message, status, notes)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,COALESCE(NULLIF($11,''),'new'),$12)
		RETURNING id
	`, l.Source, l.CompanyID, l.Name, l.CompanyName, l.Email, l.Phone, l.ServiceID, l.Budget, l.Deadline, l.Message, l.Status, l.Notes).Scan(&id)
	return id, err
}

func ListLeads(ctx context.Context, pool *pgxpool.Pool, limit, offset int) ([]Lead, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := pool.Query(ctx, `
		SELECT id, source, company_id, COALESCE(name,''), COALESCE(company_name,''),
		       email, COALESCE(phone,''), COALESCE(service_id,''), COALESCE(budget,''),
		       COALESCE(deadline,''), COALESCE(message,''), status, COALESCE(notes,''), received_at
		FROM leads
		ORDER BY received_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Lead
	for rows.Next() {
		var l Lead
		if err := rows.Scan(&l.ID, &l.Source, &l.CompanyID, &l.Name, &l.CompanyName, &l.Email, &l.Phone, &l.ServiceID, &l.Budget, &l.Deadline, &l.Message, &l.Status, &l.Notes, &l.ReceivedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
