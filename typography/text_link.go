package typography

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// link builds a text link with an animated underline.
func link(label, url string, external bool) ui.Element {
	c := ui.Current()
	if label == "" || url == "" {
		panic("typography: link needs a label and URL")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.ButtonBase().Role(ui.RoleLink).Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.TextColor(s.Palette.Accent))
	target := float32(0)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if root.Hovered() {
		target = 1
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	hover := root.AnimateTo("hover", target, ui.Snappy)
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if hover > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W * hover, H: 1}, s.Palette.Accent, 0)
		}
	})
	root.Children(func() {
		ui.Text(label)
		if external {
			arrow := ui.Icon(icon.Must("arrow-up-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			arrow.Style(s.Translate(2*hover, 0))
		}
	})
	kit.Click(root, sound.Tap, func() {
		c.OpenURL(url)
	})
	return root
}

// TextLink is a link whose underline grows on hover.
func TextLink(label, url string) ui.Element {
	return link(label, url, false)
}
