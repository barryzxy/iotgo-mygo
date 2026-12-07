package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PreviewPaneOptions tune a PreviewPane.
type PreviewPaneOptions struct {
	Empty string
}

var pageFade = s.Of(
	s.Enter(s.Opacity(0)),
	s.Exit(s.Opacity(0)),
	ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Snappy}),
)

// PreviewPane shows the selected item; content cross-fades by key.
func PreviewPane(label string, key int, o PreviewPaneOptions, content func()) ui.Element {
	if label == "" || content == nil || key < -1 {
		panic(fmt.Sprintf("overlay: PreviewPane %q needs content and a key or -1", label))
	}
	def(&o.Empty, "Select an item to preview")
	t := ui.Current().Theme()
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(label)
	return root.Children(func() {
		page := ui.Column().Style(s.ColumnStart(1), s.RowStart(1), s.Gap(t.Space(2)), pageFade).Key(key)
		if key < 0 {
			page.Children(func() { kit.Muted(o.Empty) })
			return
		}
		page.Children(content)
	})
}
