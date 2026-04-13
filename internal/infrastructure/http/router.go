package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/luuboon/erp-group-service/internal/application"
	"github.com/luuboon/erp-group-service/internal/dto"
)

func NewRouter(svc *application.GroupService) http.Handler {
	r := chi.NewRouter()
	h := NewGroupHandler(svc)

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(GatewayOnly)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		dto.OK(w, map[string]string{"status": "ok", "service": "group-service"})
	})

	r.Route("/groups", func(r chi.Router) {
		r.Get("/", h.GetAll)
		r.Post("/", h.CreateGroup)

		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetByID)
			r.Patch("/", h.UpdateGroup)
			r.Delete("/", h.DeleteGroup)

			// Gestión de miembros
			r.Post("/members", h.AddMember)
			r.Delete("/members/{userId}", h.RemoveMember)
		})
	})

	return r
}
