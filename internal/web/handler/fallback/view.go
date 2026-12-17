package fallbackweb

import (
	"gohat/internal/web/view"

	g "maragu.dev/gomponents"
)

func notFoundPage() g.Node {
	return view.Layout(
		g.Text("(404) Page not found"),
	)
}

func methodNotAllowedPage() g.Node {
	return view.Layout(
		g.Text("(405) Method not allowed"),
	)
}
