package shell

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// fakeWindow is the part of a window a Frame drives, with the calls recorded.
type fakeWindow struct {
	invalidations int
	minimized     int
	toggles       int
	closed        int
	title         string
	maximal       bool
}

func (w *fakeWindow) Invalidate() { w.invalidations++ }
func (w *fakeWindow) Minimize()   { w.minimized++ }
func (w *fakeWindow) ToggleMaximize() {
	w.toggles++
	w.maximal = !w.maximal
}
func (w *fakeWindow) IsMaximized() bool { return w.maximal }
func (w *fakeWindow) Close()            { w.closed++ }
func (w *fakeWindow) Title() string {
	if w.title == "" {
		return "Example"
	}
	return w.title
}

func fixture(o SidebarOptions) (*Frame, *fakeWindow) {
	if o.Side == nil {
		o.Side = func(c *ui.Context) { ui.Text(c, "Navigation") }
	}
	if o.Content == nil {
		o.Content = func(c *ui.Context) { ui.Text(c, "Document") }
	}
	f := newFrame(o)
	w := &fakeWindow{}
	f.host = w
	return f, w
}

// still runs frames until the chrome stops moving.
func still(tt *ui.Tester) {
	for range 12 {
		tt.Advance(time.Second)
	}
}

func click(t *testing.T, tt *ui.Tester, s string) {
	t.Helper()
	if err := tt.Click(s); err != nil {
		t.Fatal(err)
	}
}

func has(tt *ui.Tester, s string) bool {
	_, ok := tt.Find(s)
	return ok
}
