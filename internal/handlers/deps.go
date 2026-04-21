package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/julianbecerra13/nova/internal/agent"
	"github.com/julianbecerra13/nova/internal/config"
	"github.com/julianbecerra13/nova/internal/email"
)

type Deps struct {
	Cfg        *config.Config
	Pool       *pgxpool.Pool
	Claude     *agent.Claude
	Researcher *agent.Researcher
	Writer     *agent.Writer
	Mailer     *email.Resend
	Logger     *slog.Logger
}

func NewDeps(cfg *config.Config, pool *pgxpool.Pool, claude *agent.Claude, mailer *email.Resend, logger *slog.Logger) *Deps {
	return &Deps{
		Cfg:        cfg,
		Pool:       pool,
		Claude:     claude,
		Researcher: agent.NewResearcher(claude),
		Writer:     agent.NewWriter(claude),
		Mailer:     mailer,
		Logger:     logger,
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(dst)
}
