package authweb

import (
	"log/slog"
	"net/http"

	authdomain "gohat/internal/domain/auth"
	"gohat/internal/shared/config"
	"gohat/internal/shared/routes"
	"gohat/internal/web/cookie"
	"gohat/internal/web/response"

	hx "maragu.dev/gomponents-htmx/http"
)

type handler struct {
	authSrv *authdomain.Service
	cfg     *config.Config
	logger  *slog.Logger
}

func NewHandler(authSrv *authdomain.Service, cfg *config.Config, logger *slog.Logger) *handler {
	return &handler{
		authSrv: authSrv,
		cfg:     cfg,
		logger:  logger,
	}
}

func (h *handler) GetLogin(w http.ResponseWriter, r *http.Request) {
	response.Render(w, loginPage())
}

func (h *handler) GetLoginWithGoogle(w http.ResponseWriter, r *http.Request) {
	redirectURL := h.authSrv.GenerateGoogleLoginURL(r.Context())
	hx.SetRedirect(w.Header(), redirectURL)
	w.WriteHeader(http.StatusTemporaryRedirect)
}

func (h *handler) GetLoginGoogleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	s, err := h.authSrv.ProcessGoogleLogin(r.Context(), code, state)
	if err != nil {
		h.logger.Error("processing google login", "err", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	cookie.SetSession(w, s.ID.String(), s.ExpiresAt)
	http.Redirect(w, r, routes.Index, http.StatusSeeOther)
}

func (h *handler) PostLogout(w http.ResponseWriter, r *http.Request) {
	sessionIDStr, err := cookie.GetSession(r)
	if err != nil {
		h.logger.Error("retrieving session cookie", "err", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = h.authSrv.Logout(r.Context(), sessionIDStr)
	if err != nil {
		h.logger.Error("logging out user", "err", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	cookie.ClearSession(w)
	hx.SetRefresh(w.Header())
	w.WriteHeader(http.StatusAccepted)
}
