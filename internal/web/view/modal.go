package view

import (
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func modalContainer() g.Node {
	return h.Div(
		h.Class("fixed inset-0"),
		g.Text("modal container"),
	)
}

func ModalPartial() g.Node {
	// open modal
	return g.El(
		"hx-partial",
	)
}
