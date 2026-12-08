package overlay

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InfoPopover is an "i" button opening a short text.
func InfoPopover(label, text string, open *bool) ui.Element {
	c := ui.Current()
	if label == "" || text == "" || open == nil {
		panic(fmt.Sprintf("overlay: InfoPopover %q needs text and open", label))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	openSig := hostOpen(root, open)
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(7)), s.Height(t.Space(7)), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Expanded(openSig)
		bHot := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(openSig.Get() || bHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("info")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(openSig.Get())) }, ui.Snappy).Get))
		})
		b.OnClick(func() {
			openSig.Set(!openSig.Get())
			root.SetChanged()
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		ui.PopoverBase(b, openSig, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1.5), 0, 0, 0)).Style(s.MaxWidth(t.Space(64))).Style(s.Padding(t.Space(3))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			ui.Text(text)
		})
		onClosed(openSig, func() { root.SetChanged() })
	})
	moved(openSig, "InfoPopover", func() { sound.Play(sound.Open) }, nil)
	return root
}
