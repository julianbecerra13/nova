package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/julianbecerra13/nova/internal/agent"
	"github.com/julianbecerra13/nova/internal/db"
)

const (
	portfolioURL = "https://julianbecerra.netlify.app"
	quoteURL     = "https://julianbecerra.netlify.app/cotizar"
	senderName   = "Julian Becerra"
	senderRole   = "Desarrollador Full Stack"
)

// DraftForCompany triggers research (if needed) and drafts a prospecting email
// for the given company. The result is stored as pending_approval.
func (d *Deps) DraftForCompany(w http.ResponseWriter, r *http.Request) {
	id, err := pathInt64(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	ctx, cancel := timeoutCtx(r, 120*time.Second)
	defer cancel()

	company, err := db.GetCompany(ctx, d.Pool, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "company not found")
		return
	}
	if strings.TrimSpace(company.Email) == "" {
		writeError(w, http.StatusBadRequest, "company has no email on file")
		return
	}

	// 1) research (or reuse)
	research, _ := db.GetResearch(ctx, d.Pool, id)
	if research == nil && company.Website != "" {
		out, err := d.Researcher.Research(ctx, company.Website)
		if err != nil {
			d.Logger.Error("research failed", "company", id, "err", err)
			writeError(w, http.StatusBadGateway, "research failed: "+err.Error())
			return
		}
		research = &db.CompanyResearch{
			CompanyID:        id,
			Summary:          out.Summary,
			ServicesDetected: out.ServicesDetected,
			TechDetected:     out.TechDetected,
			PainPoints:       out.PainPoints,
			Opportunity:      out.Opportunity,
		}
		if err := db.UpsertResearch(ctx, d.Pool, *research); err != nil {
			d.Logger.Warn("persist research failed", "err", err)
		}
	}

	// 2) draft
	input := agent.DraftInput{
		CompanyName:    company.Name,
		CompanyWebsite: company.Website,
		QuoteURL:       quoteURL,
		PortfolioURL:   portfolioURL,
		SenderName:     senderName,
		SenderRole:     senderRole,
	}
	if research != nil {
		input.Research = agent.ResearchOutput{
			Summary:          research.Summary,
			ServicesDetected: research.ServicesDetected,
			TechDetected:     research.TechDetected,
			PainPoints:       research.PainPoints,
			Opportunity:      research.Opportunity,
		}
	}
	draft, err := d.Writer.Draft(ctx, input)
	if err != nil {
		d.Logger.Error("draft failed", "company", id, "err", err)
		writeError(w, http.StatusBadGateway, "draft failed: "+err.Error())
		return
	}

	// 3) persist
	emailID, err := db.InsertDraft(ctx, d.Pool, db.Email{
		CompanyID:    id,
		ToEmail:      company.Email,
		Subject:      draft.Subject,
		Body:         draft.Body,
		TokensInput:  draft.InputTokens,
		TokensOutput: draft.OutputTokens,
	})
	if err != nil {
		d.Logger.Error("persist draft", "err", err)
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"email_id": emailID,
		"subject":  draft.Subject,
		"body":     draft.Body,
		"tokens":   map[string]int{"input": draft.InputTokens, "output": draft.OutputTokens},
	})
}

func (d *Deps) ListPending(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 30)
	ctx, cancel := timeoutCtx(r, 5*time.Second)
	defer cancel()

	items, err := db.ListPendingApprovals(ctx, d.Pool, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

type ApproveRequest struct {
	Subject  string `json:"subject"`
	Body     string `json:"body"`
	Reviewer string `json:"reviewer"`
}

func (d *Deps) ApproveEmail(w http.ResponseWriter, r *http.Request) {
	id, err := pathInt64(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var body ApproveRequest
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if body.Reviewer == "" {
		body.Reviewer = "julian"
	}

	ctx, cancel := timeoutCtx(r, 5*time.Second)
	defer cancel()

	current, err := db.GetEmail(ctx, d.Pool, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "email not found")
		return
	}
	if body.Subject == "" {
		body.Subject = current.Subject
	}
	if body.Body == "" {
		body.Body = current.Body
	}

	if err := db.UpdateEmailForApproval(ctx, d.Pool, id, body.Subject, body.Body, body.Reviewer); err != nil {
		d.Logger.Error("approve", "err", err)
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "approved"})
}

func (d *Deps) RejectEmail(w http.ResponseWriter, r *http.Request) {
	id, err := pathInt64(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	ctx, cancel := timeoutCtx(r, 5*time.Second)
	defer cancel()
	if err := db.RejectEmail(ctx, d.Pool, id, "julian"); err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "rejected"})
}

func (d *Deps) SendApproved(w http.ResponseWriter, r *http.Request) {
	maxBatch := queryInt(r, "max", 5)
	if maxBatch > d.Cfg.MaxEmailsHour {
		maxBatch = d.Cfg.MaxEmailsHour
	}

	ctx, cancel := timeoutCtx(r, 90*time.Second)
	defer cancel()

	approved, err := db.ListApproved(ctx, d.Pool, maxBatch)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}

	sent := 0
	failed := 0
	for _, e := range approved {
		res, err := d.Mailer.Send(ctx, e.ToEmail, e.Subject, e.Body)
		if err != nil {
			d.Logger.Error("send email", "id", e.ID, "err", err)
			failed++
			continue
		}
		if err := db.MarkSent(ctx, d.Pool, e.ID, res.ID); err != nil {
			d.Logger.Error("mark sent", "id", e.ID, "err", err)
		}
		sent++
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"sent":   sent,
		"failed": failed,
		"total":  len(approved),
	})
}
