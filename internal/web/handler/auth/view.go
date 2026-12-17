package authweb

import (
	"gohat/internal/shared/routes"
	"gohat/internal/web/view"

	g "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	h "maragu.dev/gomponents/html"
)

func loginPage() g.Node {
	return view.Layout(
		h.Main(
			h.Class("flex justify-center items-center h-screen"),
			view.Button(
				hx.Get(routes.ILoginGoogle),
				hx.Swap("none"),
				g.Text("Login with Google"),
			),
		),
	)
}
