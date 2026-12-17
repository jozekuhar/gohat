package view

import (
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func Button(children ...g.Node) g.Node {
	return h.Button(
		h.Class("bg-gray-950 text-white px-2 py-1 text-sm hover:bg-gray-700"),
		g.Group(children),
	)
}
