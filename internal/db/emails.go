package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Email struct {
	ID             int64      `json:"id"`
	CompanyID      int64      `json:"company_id"`
	ToEmail        string     `json:"to_email"`
	Subject        string     `json:"subject"`
	Body           string     `json:"body"`
	BodyOriginal   string     `json:"body_original"`
	Status         string     `json:"status"`
	ReviewedBy     string     `json:"reviewed_by"`
	ReviewedAt     *time.Time `json:"reviewed_at"`
	SentAt         *time.Time `json:"sent_at"`
	ProviderMsgID  string     `json:"provider_msg_id"`
	TokensInput    int        `json:"tokens_input"`
	TokensOutput   int        `json:"tokens_output"`
	CreatedAt      time.Time  `json:"created_at"`
}

func InsertDraft(ctx context.Context, pool *pgxpool.Pool, e Email) (int64, error) {
	var id int64
	err := pool.QueryRow(ctx, `
		INSERT INTO emails (company_id, to_email, subject, body, body_original, status, tokens_input, tokens_output)
		VALUES ($1,$2,$3,$4,$4,'pending_approval',$5,$6)
		RETURNING id
	`, e.CompanyID, e.ToEmail, e.Subject, e.Body, e.TokensInput, e.TokensOutput).Scan(&id)
	return id, err
}

func ListPendingApprovals(ctx context.Context, pool *pgxpool.Pool, limit int) ([]Email, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := pool.Query(ctx, `
		SELECT id, company_id, to_email, subject, body, COALESCE(body_original,''), status,
		       COALESCE(reviewed_by,''), reviewed_at, sent_at, COALESCE(provider_msg_id,''),
		       COALESCE(tokens_input,0), COALESCE(tokens_output,0), created_at
		FROM emails
		WHERE status = 'pending_approval'
		ORDER BY created_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEmails(rows)
}

func GetEmail(ctx context.Context, pool *pgxpool.Pool, id int64) (*Email, error) {
	row := pool.QueryRow(ctx, `
		SELECT id, company_id, to_email, subject, body, COALESCE(body_original,''), status,
		       COALESCE(reviewed_by,''), reviewed_at, sent_at, COALESCE(provider_msg_id,''),
		       COALESCE(tokens_input,0), COALESCE(tokens_output,0), created_at
		FROM emails WHERE id = $1
	`, id)
	e, err := scanEmail(row)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func UpdateEmailForApproval(ctx context.Context, pool *pgxpool.Pool, id int64, subject, body, reviewer string) error {
	_, err := pool.Exec(ctx, `
		UPDATE emails
		SET subject = $2, body = $3, status = 'approved',
		    reviewed_by = $4, reviewed_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND status IN ('pending_approval','draft')
	`, id, subject, body, reviewer)
	return err
}

func RejectEmail(ctx context.Context, pool *pgxpool.Pool, id int64, reviewer string) error {
	_, err := pool.Exec(ctx, `
		UPDATE emails SET status = 'rejected_by_human', reviewed_by = $2, reviewed_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`, id, reviewer)
	return err
}

func MarkSent(ctx context.Context, pool *pgxpool.Pool, id int64, providerMsgID string) error {
	_, err := pool.Exec(ctx, `
		UPDATE emails SET status = 'sent', sent_at = NOW(), provider_msg_id = $2, updated_at = NOW()
		WHERE id = $1
	`, id, providerMsgID)
	return err
}

func ListApproved(ctx context.Context, pool *pgxpool.Pool, limit int) ([]Email, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := pool.Query(ctx, `
		SELECT id, company_id, to_email, subject, body, COALESCE(body_original,''), status,
		       COALESCE(reviewed_by,''), reviewed_at, sent_at, COALESCE(provider_msg_id,''),
		       COALESCE(tokens_input,0), COALESCE(tokens_output,0), created_at
		FROM emails
		WHERE status = 'approved'
		ORDER BY reviewed_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEmails(rows)
}

func scanEmail(row pgx.Row) (Email, error) {
	var e Email
	err := row.Scan(&e.ID, &e.CompanyID, &e.ToEmail, &e.Subject, &e.Body, &e.BodyOriginal, &e.Status,
		&e.ReviewedBy, &e.ReviewedAt, &e.SentAt, &e.ProviderMsgID, &e.TokensInput, &e.TokensOutput, &e.CreatedAt)
	return e, err
}

func scanEmails(rows pgx.Rows) ([]Email, error) {
	var out []Email
	for rows.Next() {
		e, err := scanEmail(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
