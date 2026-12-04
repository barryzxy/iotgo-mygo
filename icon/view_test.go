package icon

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// View draws a parsed SVG without a pane around it.
func TestViewDraws(t *testing.T) {
	ui.Render(func(c *ui.Context) { View(c, Must("search")).Size(16, 16) }, 20, 20, 1)
}

// View without an SVG panics at draw time.
func TestViewNeedsSVG(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("View(nil) did not panic")
		}
	}()
	ui.Render(func(c *ui.Context) { View(c, nil) }, 10, 10, 1)
}
