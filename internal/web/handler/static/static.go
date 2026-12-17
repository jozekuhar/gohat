package staticweb

import (
	"net/http"

	"gohat"
)

type handler struct{}

func NewHandler() *handler {
	return &handler{}
}

func (v *handler) GetStatic(w http.ResponseWriter, r *http.Request) {
	http.FileServerFS(gohat.Static).ServeHTTP(w, r)
}
