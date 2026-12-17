package exampleweb

import (
	"fmt"
	"time"

	"gohat/internal/shared/routes"
	"gohat/internal/web/view"

	g "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	h "maragu.dev/gomponents/html"
)

const idSSEContent = "sse-content"

func examplePage(currentTime time.Time) g.Node {
	return view.Layout(
		h.Main(
			h.Class("px-6 py-6 mx-auto space-y-4 max-w-7xl"),
			h.Div(
				h.Class("flex justify-between items-center"),
				h.Div(
					h.Class("text-sm"),
					g.Textf("Current date is: %s", currentTime.Format("02.01.2006")),
				),
				view.Button(
					hx.Post(routes.ILogout),
					g.Text("Logout"),
				),
			),
			h.Div(
				h.Class("flex gap-4"),
				view.Button(
					hx.Get(routes.IExampleModal),
					hx.Swap("none"),
					h.Type("button"),
					g.Text("Open modal"),
				),
				view.Button(
					hx.Get(routes.IExampleToast),
					hx.Swap("none"),
					h.Type("button"),
					g.Text("Create toast"),
				),
				view.Button(
					hx.Get(routes.IExampleLongRequest),
					hx.Swap("none"),
					h.Type("button"),
					g.Text("Long request"),
				),
				view.Button(
					// TODO: custom component
					g.Attr("hx-sse:connect", routes.IExampleSSERequest),
					hx.Target(fmt.Sprintf("#%s", idSSEContent)),
					hx.Swap("append"),
					h.Type("button"),
					g.Text("SSE Request"),
				),
				h.A(
					hx.Boost("true"),
					h.Href("/none-existing"),
					g.Text("Not Found"),
				),
			),
			exampleSSEContent(),
		),
	)
}

func exampleSSEContent() g.Node {
	return h.Div(
		h.ID(idSSEContent),
	)
}
