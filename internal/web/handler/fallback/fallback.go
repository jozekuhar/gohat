package fallbackweb

import (
	"net/http"

	"gohat/internal/web/response"
)

type handler struct{}

func NewHandler() *handler {
	return &handler{}
}

func (h *handler) GetNotFound(w http.ResponseWriter, r *http.Request) {
	response.Status(w, http.StatusNotFound)
	response.Render(w, notFoundPage())
}

func (h *handler) GetMethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	response.Status(w, http.StatusMethodNotAllowed)
	response.Render(w, methodNotAllowedPage())
}
