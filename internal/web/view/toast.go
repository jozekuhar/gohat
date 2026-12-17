package view

import (
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func toastContainer() g.Node {
	return h.Div(
		h.Class("fixed inset-0"),
		g.Text("toast container"),
	)
}

func ToastPartial() g.Node {
	return g.El(
		"hx-partial",
	)
}
