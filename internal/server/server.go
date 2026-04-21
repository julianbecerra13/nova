package server

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/julianbecerra13/nova/internal/agent"
	"github.com/julianbecerra13/nova/internal/config"
	"github.com/julianbecerra13/nova/internal/email"
	"github.com/julianbecerra13/nova/internal/handlers"
)

type Server struct {
	deps   *handlers.Deps
	router http.Handler
}

func New(cfg *config.Config, pool *pgxpool.Pool, claude *agent.Claude, mailer *email.Resend, logger *slog.Logger) *Server {
	deps := handlers.NewDeps(cfg, pool, claude, mailer, logger)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Compress(5))

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			"https://julianbecerra.netlify.app",
			"http://localhost:3000",
			"http://localhost:5173",
		},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/health", deps.Health)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/companies", func(r chi.Router) {
			r.Get("/", deps.ListCompanies)
			r.Post("/", deps.CreateCompany)
			r.Post("/import", deps.ImportCSV)
			r.Get("/{id}", deps.GetCompany)
			r.Post("/{id}/draft-email", deps.DraftForCompany)
		})

		r.Route("/emails", func(r chi.Router) {
			r.Get("/pending", deps.ListPending)
			r.Post("/{id}/approve", deps.ApproveEmail)
			r.Post("/{id}/reject", deps.RejectEmail)
			r.Post("/send-approved", deps.SendApproved)
		})

		r.Route("/leads", func(r chi.Router) {
			r.Get("/", deps.ListLeads)
		})

		r.Post("/webhooks/quote-form", deps.WebhookQuoteForm)
	})

	return &Server{deps: deps, router: r}
}

func (s *Server) Router() http.Handler {
	return s.router
}
