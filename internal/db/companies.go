package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Company struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Website   string    `json:"website"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	City      string    `json:"city"`
	Country   string    `json:"country"`
	Industry  string    `json:"industry"`
	Notes     string    `json:"notes"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
}

type CompanyResearch struct {
	ID               int64     `json:"id"`
	CompanyID        int64     `json:"company_id"`
	Summary          string    `json:"summary"`
	ServicesDetected string    `json:"services_detected"`
	TechDetected     string    `json:"tech_detected"`
	PainPoints       string    `json:"pain_points"`
	Opportunity      string    `json:"opportunity"`
	ResearchedAt     time.Time `json:"researched_at"`
}

func InsertCompany(ctx context.Context, pool *pgxpool.Pool, c Company) (int64, error) {
	const q = `
		INSERT INTO companies (name, website, email, phone, city, country, industry, notes, source)
		VALUES ($1,$2,$3,$4,$5,$6,COALESCE(NULLIF($7,''),'Colombia'),$8,$9)
		RETURNING id
	`
	var id int64
	err := pool.QueryRow(ctx, q,
		c.Name, c.Website, c.Email, c.Phone, c.City, c.Country, c.Industry, c.Notes, c.Source,
	).Scan(&id)
	return id, err
}

func ListCompanies(ctx context.Context, pool *pgxpool.Pool, limit, offset int) ([]Company, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := pool.Query(ctx, `
		SELECT id, name, COALESCE(website,''), COALESCE(email,''), COALESCE(phone,''),
		       COALESCE(city,''), COALESCE(country,''), COALESCE(industry,''),
		       COALESCE(notes,''), COALESCE(source,''), created_at
		FROM companies
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Company
	for rows.Next() {
		var c Company
		if err := rows.Scan(&c.ID, &c.Name, &c.Website, &c.Email, &c.Phone, &c.City, &c.Country, &c.Industry, &c.Notes, &c.Source, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func GetCompany(ctx context.Context, pool *pgxpool.Pool, id int64) (*Company, error) {
	var c Company
	err := pool.QueryRow(ctx, `
		SELECT id, name, COALESCE(website,''), COALESCE(email,''), COALESCE(phone,''),
		       COALESCE(city,''), COALESCE(country,''), COALESCE(industry,''),
		       COALESCE(notes,''), COALESCE(source,''), created_at
		FROM companies WHERE id = $1
	`, id).Scan(&c.ID, &c.Name, &c.Website, &c.Email, &c.Phone, &c.City, &c.Country, &c.Industry, &c.Notes, &c.Source, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func UpsertResearch(ctx context.Context, pool *pgxpool.Pool, r CompanyResearch) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO company_research (company_id, summary, services_detected, tech_detected, pain_points, opportunity)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (company_id) DO UPDATE SET
			summary = EXCLUDED.summary,
			services_detected = EXCLUDED.services_detected,
			tech_detected = EXCLUDED.tech_detected,
			pain_points = EXCLUDED.pain_points,
			opportunity = EXCLUDED.opportunity,
			researched_at = NOW()
	`, r.CompanyID, r.Summary, r.ServicesDetected, r.TechDetected, r.PainPoints, r.Opportunity)
	return err
}

func GetResearch(ctx context.Context, pool *pgxpool.Pool, companyID int64) (*CompanyResearch, error) {
	var r CompanyResearch
	err := pool.QueryRow(ctx, `
		SELECT id, company_id, COALESCE(summary,''), COALESCE(services_detected,''),
		       COALESCE(tech_detected,''), COALESCE(pain_points,''), COALESCE(opportunity,''), researched_at
		FROM company_research WHERE company_id = $1
	`, companyID).Scan(&r.ID, &r.CompanyID, &r.Summary, &r.ServicesDetected, &r.TechDetected, &r.PainPoints, &r.Opportunity, &r.ResearchedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}
