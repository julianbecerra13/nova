package handlers

import (
	"net/http"
	"time"

	"github.com/julianbecerra13/nova/internal/db"
)

func (d *Deps) ListLeads(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 50)
	offset := queryInt(r, "offset", 0)
	ctx, cancel := timeoutCtx(r, 5*time.Second)
	defer cancel()

	items, err := db.ListLeads(ctx, d.Pool, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

// WebhookQuoteForm receives submissions from the /cotizar form.
// Accepts either JSON or Formspree-style application/x-www-form-urlencoded.
func (d *Deps) WebhookQuoteForm(w http.ResponseWriter, r *http.Request) {
	// simple shared-secret auth via query string for Formspree webhooks
	secret := r.URL.Query().Get("secret")
	if d.Cfg.WebhookSecret != "" && secret != d.Cfg.WebhookSecret {
		writeError(w, http.StatusUnauthorized, "invalid secret")
		return
	}

	lead := db.Lead{Source: "quote_form"}
	ct := r.Header.Get("Content-Type")
	switch {
	case len(ct) >= 16 && ct[:16] == "application/json":
		var body struct {
			Name    string `json:"nombre"`
			Company string `json:"empresa"`
			Email   string `json:"email"`
			Phone   string `json:"telefono"`
			Service string `json:"servicio"`
			Budget  string `json:"presupuesto"`
			Dead    string `json:"plazo"`
			Msg     string `json:"mensaje"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		lead.Name = body.Name
		lead.CompanyName = body.Company
		lead.Email = body.Email
		lead.Phone = body.Phone
		lead.ServiceID = body.Service
		lead.Budget = body.Budget
		lead.Deadline = body.Dead
		lead.Message = body.Msg
	default:
		if err := r.ParseForm(); err != nil {
			writeError(w, http.StatusBadRequest, "invalid form")
			return
		}
		lead.Name = r.FormValue("nombre")
		lead.CompanyName = r.FormValue("empresa")
		lead.Email = r.FormValue("email")
		lead.Phone = r.FormValue("telefono")
		lead.ServiceID = r.FormValue("servicio")
		lead.Budget = r.FormValue("presupuesto")
		lead.Deadline = r.FormValue("plazo")
		lead.Message = r.FormValue("mensaje")
	}

	if lead.Email == "" {
		writeError(w, http.StatusBadRequest, "email is required")
		return
	}

	ctx, cancel := timeoutCtx(r, 5*time.Second)
	defer cancel()
	id, err := db.InsertLead(ctx, d.Pool, lead)
	if err != nil {
		d.Logger.Error("insert lead", "err", err)
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"lead_id": id})
}
