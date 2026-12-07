package navigation

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// SegmentNav is a segmented header pushing r's pages.
func SegmentNav(label string, r *ui.Router, pages []Page) ui.Element {
	at := routed("SegmentNav", label, r, pages)
	names := make([]string, len(pages))
	for i, p := range pages {
		names[i] = p.Name
	}
	root := choice.Segments(label, names, &at)
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	root.OnChange(func() {
		r.Push(pages[at].Path)
		kit.Log("SegmentNav", "pushed", "index", at)
	})
	return root
}
