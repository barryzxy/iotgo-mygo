package agent

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReasoningOptions tune a Reasoning panel.
type ReasoningOptions struct {
	// Took is the thinking time; zero shows Title alone.
	Took time.Duration
	// Title is the plain header; Format words it with Took.
	Title, Format string
}

// Reasoning is a collapsible reasoning panel; height springs.
func Reasoning(body string, open *bool, o ReasoningOptions) ui.Element {
	c := ui.Current()
	if body == "" || open == nil || o.Took < 0 {
		panic("agent: Reasoning needs a body, open and a time not negative")
	}
	def(&o.Title, "Reasoning")
	def(&o.Format, "Thought for %ds")
	title := o.Title
	if o.Took > 0 {
		title = fmt.Sprintf(o.Format, int64((o.Took+time.Second/2)/time.Second))
	}
	t := ui.Untrack(c.Theme)
	ogen := extGen(func() bool { return *open })
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	var head ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		head = kit.Press(ui.ButtonBase().Label(title).Style(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)).Checked(func() bool { return *open }))
		headHot := wireHover(head)
		head.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(headHot.Get())) }, ui.Snappy).Get))
		head.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(headHot.Get())) }, ui.Snappy).Get))
		head.Children(func() {
			ui.Icon(icon.Must("brain")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(title).Style(s.FontSize(t.Rem(0.9)), s.NoShrink(true))
			ch := ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			turn := ui.AnimateTo(func() float32 { return unit(*open) }, ui.Snappy)
			ch.Style(s.Rotate(func() float32 { return -90 + 90*turn.Get() }))
		})
		layout.Collapse(func() bool { _ = ogen.Get(); return *open }, func() {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .PaddingStart(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingStart(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.PaddingStart(t.Space(3))).Children(func() {
				ui.Box().Style(s.Width(2), s.Radius(1), s.Background(s.Palette.Border))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(body).Style(s.FontSize(t.Rem(0.9)), s.Grow(1), s.Wrap(true))
			})
		})
	})
	head.OnClick(func() {
		*open = !*open
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Reasoning", "open", *open)
	})
	return root
}
