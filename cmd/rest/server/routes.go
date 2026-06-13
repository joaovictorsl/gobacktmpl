package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/joaovictorsl/gobacktmpl/cmd/rest/handlers"
	"github.com/joaovictorsl/gobacktmpl/cmd/rest/middleware"
)

func (srv *Server) setupRoutes() {
	srv.router.Use(http.NewCrossOriginProtection().Handler)

	srv.setupAuthRoutes()
	srv.setupUserRoutes()
}

func (srv *Server) setupAuthRoutes() {
	srv.router.Get("/auth/{provider}", handlers.HandleOAuth(srv.app))
	srv.router.Get("/auth/{provider}/callback", handlers.HandleOAuthCallback(srv.app, srv.cfg.PostLoginRedirect))
	srv.router.Post("/auth/refresh", handlers.HandleRefresh(srv.app))
	srv.router.Post("/auth/signout", handlers.HandleSignOut(srv.app))
}

func (srv *Server) setupUserRoutes() {
	srv.router.Group(func(r chi.Router) {
		r.Use(middleware.RequiresAuth(srv.app))
		r.Get("/users/me", handlers.HandleGetMe(srv.app))
	})
}
