package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThreadOptions tune a Thread.
type ThreadOptions struct {
	// One and Many word the count, "%d" taking it.
	One, Many string
}

// Thread shows a reply count that opens a side thread.
func Thread(replies int, open *bool, o ThreadOptions) ui.Element {
	c := ui.Current()
	if replies < 0 || open == nil {
		panic("chat: Thread needs a reply count and open")
	}
	def(&o.One, "%d reply")
	def(&o.Many, "%d replies")
	word := o.Many
	if replies == 1 {
		word = o.One
	}
	label := fmt.Sprintf(word, replies)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Press(ui.ButtonBase().Label(label).Style(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)).Checked(*open))
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.12 * unit(root.Hovered() || *open)) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.Accent))
	root.Children(func() {
		ui.Icon(icon.Must("message-circle")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(label).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.SingleLine(true))
		ch := ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		ch.Style(s.Rotate(90 * ch.AnimateTo("turn", unit(*open), ui.Snappy)))
	})
	// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*open = !*open
		root.SetChanged()
		if *open {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
		kit.Log("Thread", "open", *open)
	})
	return root
}
