package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (srv *Server) router() http.Handler {
	mux := chi.NewRouter()

	mux.Use(middleware.Recoverer)
	mux.Use(middleware.Logger)
	mux.Use(middleware.Heartbeat("/ping"))
	mux.Use(srv.logger)

	mux.Post("/api/v1/register", srv.register)
	mux.Post("/api/v1/login", srv.login)
	mux.Post("/api/v1/refresh", srv.refresh)

	mux.Route("/api/v1", func(r chi.Router) {
		r.Use(srv.jwtValidation)
		r.Route("/teams", func(r chi.Router) {
			r.Post("/", srv.createTeam)
			r.Get("/", srv.getTeams)
			r.Post("/{id}/invite", srv.inviteUser)
		})

		r.Route("/tasks", func(r chi.Router) {
			r.Post("/", srv.createTask)
			r.Get("/", srv.getTasks)
			r.Put("/{id}", srv.updateTask)

			r.Post("/{id}/comments", srv.createComment)

			r.Get("/{id}/history", srv.getHistory)
		})
	})

	return mux
}
