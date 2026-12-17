package exampleweb

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"gohat/internal/shared/clock"
	"gohat/internal/web/response"
)

type handler struct {
	clock  clock.Clock
	logger *slog.Logger
}

func NewHandler(logger *slog.Logger, clock clock.Clock) *handler {
	return &handler{
		clock:  clock,
		logger: logger,
	}
}

func (h *handler) GetExample(w http.ResponseWriter, r *http.Request) {
	h.logger.Debug("example page visited")

	currentTime := h.clock.NowUTC()

	response.Render(w, examplePage(currentTime))
}

func (h *handler) GetExampleModal(w http.ResponseWriter, r *http.Request) {
	// web.Render(w, ExampleModalContent())
}

func (h *handler) GetExampleToast(w http.ResponseWriter, r *http.Request) {
	// web.Render(w, ExampleToastContent())
}

func (h *handler) GetExampleLongRequest(w http.ResponseWriter, r *http.Request) {
	time.Sleep(time.Second * 5)
}

func (h *handler) GetExampleSSERequest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	rc := http.NewResponseController(w)
	i := 0

	for {
		_, err := fmt.Fprintf(w, "data: streaming response: %d, \n\n", i)
		if err != nil {
			return
		}

		err = rc.Flush()
		if err != nil {
			return
		}

		i++
		time.Sleep(200 * time.Millisecond)
	}
}
