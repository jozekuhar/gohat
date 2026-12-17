package view

import (
	g "maragu.dev/gomponents"
	c "maragu.dev/gomponents/components"
	h "maragu.dev/gomponents/html"
)

func Layout(children ...g.Node) g.Node {
	return c.HTML5(c.HTML5Props{
		Title:       "Gohat",
		Description: "Gohat is template for website with Golang, HTMX, AlpineJS and Tailwind",
		Language:    "en-US",
		Head: g.Group{
			favicons(),
			g.Map(getCSSPaths("view"), func(path string) g.Node {
				return h.Link(h.Rel("stylesheet"), h.Href(path))
			}),
		},
		Body: g.Group{
			h.Class("bg-gray-50"),
			g.Map(children, func(node g.Node) g.Node {
				return node
			}),
			// TODO(jozekuhar): finish containers
			// modalContainer(),
			// toastContainer(),
			h.Script(h.Type("module"), h.Src(getAssetPath("view"))),
		},
		HTMLAttrs: g.Group{
			h.Class("scroll-smooth scrollbar-gutter-stable"),
		},
	})
}
