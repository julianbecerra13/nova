package handlers

import (
	"encoding/csv"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/julianbecerra13/nova/internal/db"
)

func (d *Deps) CreateCompany(w http.ResponseWriter, r *http.Request) {
	var c db.Company
	if err := decodeJSON(r, &c); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if strings.TrimSpace(c.Name) == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if c.Source == "" {
		c.Source = "manual"
	}

	ctx, cancel := timeoutCtx(r, 5*time.Second)
	defer cancel()
	id, err := db.InsertCompany(ctx, d.Pool, c)
	if err != nil {
		d.Logger.Error("insert company", "err", err)
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	c.ID = id
	writeJSON(w, http.StatusCreated, c)
}

func (d *Deps) ListCompanies(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 50)
	offset := queryInt(r, "offset", 0)

	ctx, cancel := timeoutCtx(r, 5*time.Second)
	defer cancel()
	companies, err := db.ListCompanies(ctx, d.Pool, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": companies,
		"count": len(companies),
	})
}

// ImportCSV accepts a multipart upload named "file" with columns:
// name, website, email, phone, city, industry, notes
// The first row MUST be the header.
func (d *Deps) ImportCSV(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing 'file' field")
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1

	rows, err := reader.ReadAll()
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid csv: "+err.Error())
		return
	}
	if len(rows) < 2 {
		writeError(w, http.StatusBadRequest, "csv needs header + at least one row")
		return
	}

	header := make(map[string]int)
	for i, col := range rows[0] {
		header[strings.ToLower(strings.TrimSpace(col))] = i
	}

	ctx, cancel := timeoutCtx(r, 60*time.Second)
	defer cancel()

	inserted := 0
	errorsList := []string{}
	for i, row := range rows[1:] {
		c := db.Company{
			Name:     pick(row, header, "name", "nombre"),
			Website:  pick(row, header, "website", "web", "url"),
			Email:    pick(row, header, "email", "correo"),
			Phone:    pick(row, header, "phone", "telefono", "teléfono"),
			City:     pick(row, header, "city", "ciudad"),
			Industry: pick(row, header, "industry", "industria", "sector"),
			Notes:    pick(row, header, "notes", "notas"),
			Source:   "csv_import",
		}
		if strings.TrimSpace(c.Name) == "" {
			continue
		}
		if _, err := db.InsertCompany(ctx, d.Pool, c); err != nil {
			errorsList = append(errorsList, "row "+itoa(i+2)+": "+err.Error())
			continue
		}
		inserted++
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"inserted": inserted,
		"errors":   errorsList,
	})
}

func (d *Deps) GetCompany(w http.ResponseWriter, r *http.Request) {
	id, err := pathInt64(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	ctx, cancel := timeoutCtx(r, 5*time.Second)
	defer cancel()
	company, err := db.GetCompany(ctx, d.Pool, id)
	if err != nil {
		writeError(w, http.StatusNotFound, "company not found")
		return
	}
	research, _ := db.GetResearch(ctx, d.Pool, id)
	writeJSON(w, http.StatusOK, map[string]any{
		"company":  company,
		"research": research,
	})
}

func pick(row []string, header map[string]int, keys ...string) string {
	for _, k := range keys {
		if idx, ok := header[k]; ok && idx < len(row) {
			return strings.TrimSpace(row[idx])
		}
	}
	return ""
}

func itoa(i int) string {
	const digits = "0123456789"
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var b [20]byte
	pos := len(b)
	for i > 0 {
		pos--
		b[pos] = digits[i%10]
		i /= 10
	}
	if neg {
		pos--
		b[pos] = '-'
	}
	return string(b[pos:])
}
