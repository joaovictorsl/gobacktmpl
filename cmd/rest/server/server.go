package server

import (
	"context"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/joaovictorsl/gobacktmpl/cmd/rest/config"
	"github.com/joaovictorsl/gobacktmpl/internal"
)

type Server struct {
	app    *internal.Application
	cfg    *config.Config
	router *chi.Mux
}

func New(
	app *internal.Application,
	cfg *config.Config,
) *Server {
	return &Server{
		app:    app,
		cfg:    cfg,
		router: chi.NewRouter(),
	}
}

func (srv *Server) Run() {
	shutdownTimeout := srv.cfg.Timeouts.Shutdown
	addr := srv.cfg.Address
	httpSrv := http.Server{
		Addr:         addr,
		Handler:      srv.router,
		ReadTimeout:  srv.cfg.Timeouts.RequestRead,
		WriteTimeout: srv.cfg.Timeouts.RequestWrite,
	}

	srv.setupRoutes()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	go func() {
		slog.Info("server started", "addr", addr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error(
				"starting web server",
				"error", err,
				"addr", httpSrv.Addr,
			)
			cancel()
		}
	}()

	<-ctx.Done()

	ctx, cancel = context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := httpSrv.Shutdown(ctx); err != nil {
		slog.Error(
			"shutting down",
			"error", err,
		)
	}
}
