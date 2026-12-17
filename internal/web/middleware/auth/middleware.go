package authmdw

import (
	"log/slog"
	"net/http"

	authdomain "gohat/internal/domain/auth"
	"gohat/internal/shared/ctxutil"
	"gohat/internal/shared/routes"
	"gohat/internal/web/cookie"
)

type middleware struct {
	authSrv *authdomain.Service
	logger  *slog.Logger
}

func NewMiddleware(authSrv *authdomain.Service, logger *slog.Logger) *middleware {
	return &middleware{
		authSrv: authSrv,
		logger:  logger,
	}
}

func (m *middleware) RequireGuest(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sessionIDStr, err := cookie.GetSession(r)
		if err != nil {
			handler.ServeHTTP(w, r)
			return
		}

		_, err = m.authSrv.VerifySession(r.Context(), sessionIDStr)
		if err != nil {
			m.logger.Warn("verifying session", "err", err)
			cookie.ClearSession(w)
			handler.ServeHTTP(w, r)
			return
		}

		http.Redirect(w, r, routes.Index, http.StatusSeeOther)
	})
}

func (m *middleware) RequireAuth(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sessionIDStr, err := cookie.GetSession(r)
		if err != nil {
			http.Redirect(w, r, routes.Login, http.StatusSeeOther)
			return
		}

		s, err := m.authSrv.VerifySession(r.Context(), sessionIDStr)
		if err != nil {
			m.logger.Warn("verifying session", "err", err)
			cookie.ClearSession(w)
			http.Redirect(w, r, routes.Login, http.StatusSeeOther)
			return
		}

		ctx := ctxutil.WithUserID(r.Context(), s.UserID)
		handler.ServeHTTP(w, r.WithContext(ctx))
	})
}
