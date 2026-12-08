package agent

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Citation is a numbered chip opening a source.
func Citation(n int, src Source) ui.Element {
	c := ui.Current()
	if n < 1 {
		panic(fmt.Sprintf("agent: Citation %d needs a number from 1", n))
	}
	validSource("Citation", src)
	t := ui.Untrack(c.Theme)
	name := strconv.Itoa(n)
	// TODO(mygo 1.0): .MinWidth(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Press(ui.ButtonBase().Label(name+" "+src.Title).Tooltip(src.Title+" · "+src.Host).Style(s.AlignSelf(s.Center), s.Align(s.Center), s.Justify(s.Center), s.MinWidth(t.Space(5)), s.Padding(t.Space(0.25), t.Space(1.25)), s.Radius(999)))
	rootHot := wireHover(root)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.12).Mix(t.Accent, unit(rootHot.Get())) }, ui.Snappy).Get))
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	root.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentText, unit(rootHot.Get())) }, ui.Snappy).Get))
	kit.Lift(root)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(name).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
	})
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	root.OnClick(func() {
		if ui.SafeToOpen(src.URL) {
			c.OpenURL(src.URL)
		}
		root.SetChanged()
		sound.Play(sound.Open)
		kit.Log("Citation", "opened", "index", n)
	})
	return root
}
