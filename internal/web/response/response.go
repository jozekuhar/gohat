package response

import (
	"log"
	"net/http"

	g "maragu.dev/gomponents"
)

func Status(w http.ResponseWriter, statusCode int) {
	w.WriteHeader(statusCode)
}

func Render(w http.ResponseWriter, n g.Node) {
	err := n.Render(w)
	if err != nil {
		log.Printf("render node: %v", err)
	}
}
