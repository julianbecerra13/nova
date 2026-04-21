package handlers

import (
	"net/http"
	"time"
)

func (d *Deps) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := timeoutCtx(r, 2*time.Second)
	defer cancel()

	dbErr := d.Pool.Ping(ctx)
	status := "ok"
	code := http.StatusOK
	if dbErr != nil {
		status = "degraded"
		code = http.StatusServiceUnavailable
	}

	writeJSON(w, code, map[string]any{
		"status": status,
		"time":   time.Now().UTC().Format(time.RFC3339),
		"db":     dbErr == nil,
	})
}
