package server

import (
	"user-management/cmd/gateway/internal/handler"
	"user-management/cmd/gateway/internal/middleware"
	"user-management/cmd/gateway/internal/ws"
	userclient "user-management/pkg/userclient"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func NewRouter(client *userclient.Client) *chi.Mux {
	r := chi.NewRouter()

	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.RequestLogger)

	h := handler.NewUserHandler(client)
	r.Route("/api/v1/users", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.List)
		r.Get("/{id}", h.Get)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})

	wsHandler := ws.NewHandler(client)
	r.Get("/ws", wsHandler.ServeWS)

	return r
}
