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
	// Empty shows while nothing is selected.
	Empty string
}

// PreviewPane shows the selected item; content cross-fades by key.
func PreviewPane(label string, key int, o PreviewPaneOptions, content func()) ui.Element {
	c := ui.Current()
	if label == "" || content == nil || key < -1 {
		panic(fmt.Sprintf("overlay: PreviewPane %q needs content and a key or -1", label))
	}
	def(&o.Empty, "Select an item to preview")
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(label)
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	fade := ui.ElementTransition{Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	return root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(key)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		page := ui.Column().Style(s.ColumnStart(1), s.RowStart(1), s.Gap(t.Space(2))).Transition(fade)
		if key < 0 {
			page.Children(func() { kit.Muted(o.Empty) })
			return
		}
		page.Children(content)
	})
}
