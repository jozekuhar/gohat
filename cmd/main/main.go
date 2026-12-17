package main

import (
	"context"
	"log"
	"net/http"

	authdomain "gohat/internal/domain/auth"
	"gohat/internal/provider/db"
	"gohat/internal/shared/clock"
	"gohat/internal/shared/config"
	"gohat/internal/shared/logger"
	"gohat/internal/shared/routes"
	authweb "gohat/internal/web/handler/auth"
	exampleweb "gohat/internal/web/handler/example"
	fallbackweb "gohat/internal/web/handler/fallback"
	staticweb "gohat/internal/web/handler/static"
	authmdw "gohat/internal/web/middleware/auth"
	"gohat/internal/web/view"

	"github.com/go-chi/chi/v5"
)

func main() {
	ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Panicf("loading config: %s", err)
	}

	logger := logger.New(cfg.Debug)

	systemClock := clock.NewSystemClock()

	pool, err := db.LoadPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Panicf("loading postgres: %s", err)
	}

	err = view.LoadManifest()
	if err != nil {
		log.Panicf("loading manifest: %s", err)
	}

	r := chi.NewRouter()

	baseRepo := db.NewBaseRepository(pool)

	authRepo := authdomain.NewRepository(baseRepo)

	authSrv := authdomain.NewService(authRepo, cfg)

	staticHdl := staticweb.NewHandler()
	fallbackHdl := fallbackweb.NewHandler()
	exampleHdl := exampleweb.NewHandler(logger, systemClock)
	authHdl := authweb.NewHandler(authSrv, cfg, logger)

	authMdw := authmdw.NewMiddleware(authSrv, logger)

	r.Group(func(r chi.Router) {
		r.Get(routes.Static, staticHdl.GetStatic)
		r.NotFound(fallbackHdl.GetNotFound)
		r.MethodNotAllowed(fallbackHdl.GetMethodNotAllowed)
	})

	r.Group(func(r chi.Router) {
		r.Use(authMdw.RequireGuest)
		r.Get(routes.Login, authHdl.GetLogin)
		r.Get(routes.ILoginGoogle, authHdl.GetLoginWithGoogle)
		r.Get(routes.ILoginGoogleCallback, authHdl.GetLoginGoogleCallback)
	})

	r.Group(func(r chi.Router) {
		r.Use(authMdw.RequireAuth)
		r.Get(routes.Index, exampleHdl.GetExample)
		r.Get(routes.IExampleModal, exampleHdl.GetExampleModal)
		r.Get(routes.IExampleToast, exampleHdl.GetExampleToast)
		r.Get(routes.IExampleLongRequest, exampleHdl.GetExampleLongRequest)
		r.Get(routes.IExampleSSERequest, exampleHdl.GetExampleSSERequest)
		r.Post(routes.ILogout, authHdl.PostLogout)
	})

	if err := http.ListenAndServe(cfg.Port, r); err != nil {
		log.Panicf("running server on port: %s", cfg.Port)
	}
}
