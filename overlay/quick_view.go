package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuickViewOptions tune a QuickView.
type QuickViewOptions struct {
	// Close names the close button.
	Close string
}

// QuickView is a preview card scaling up over its anchor.
func QuickView(anchor ui.Element, title string, open *bool, o QuickViewOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: QuickView %q needs open and content", title))
	}
	def(&o.Close, "Close")
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	openSig := hostOpen(root, open)
	ui.PopoverBase(anchor, openSig, func(panel ui.Element) {
		panel.Style(s.Width(t.Space(90)), s.Padding(t.Space(4)), s.Radius(t.Radius*1.5), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.2)}), s.Origin(0.5, 0.5))
		kit.Arrive(panel, s.Transform{Scale: 0.85}, 0)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
			heading(title, o.Close).OnClick(func() {
				openSig.Set(false)
			})
			content()
		})
	})
	onClosed(openSig, func() { root.SetChanged() })
	moved(openSig, "QuickView", func() { sound.Play(sound.Open) }, nil)
	return root
}
