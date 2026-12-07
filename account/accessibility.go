package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A11y holds accessibility choices; TextSize runs 0 to 3.
type A11y struct {
	ReduceMotion, HighContrast bool
	TextSize                   int
}

// AccessibilityOptions word the card; Size takes the step number.
type AccessibilityOptions struct{ Title, Motion, MotionNote, Contrast, ContrastNote, Text, Size, Glyph, Sample string }

// Accessibility sets motion, contrast, and text size; cue Toggle.
func Accessibility(value *A11y, o AccessibilityOptions) ui.Element {
	c := ui.Current()
	if value == nil || value.TextSize < 0 || value.TextSize > 3 {
		panic(fmt.Sprintf("account: Accessibility %q needs a value with text size 0..3", o.Title))
	}
	def(&o.Title, "Accessibility")
	def(&o.Motion, "Reduce motion")
	def(&o.MotionNote, "Fewer animations across the app.")
	def(&o.Contrast, "High contrast")
	def(&o.ContrastNote, "Stronger borders and text.")
	def(&o.Text, "Text size")
	def(&o.Size, "Text size %d")
	def(&o.Glyph, "Aa")
	def(&o.Sample, "The quick brown fox jumps over the lazy dog.")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		head("accessibility", o.Title, "")
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for k, row := range []struct {
			title, note, mark string
			on                *bool
		}{{o.Motion, o.MotionNote, "move", &value.ReduceMotion}, {o.Contrast, o.ContrastNote, "contrast", &value.HighContrast}} {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(k)
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(row.title).Style(s.Width(s.Fill), s.Padding(t.Space(2), 0), s.Radius(t.Radius)).
				Role(ui.RoleSwitch).Checked(*row.on))
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
					ink := s.Palette.TextMuted
					if *row.on {
						ink = s.Palette.Accent
					}
					tile(row.mark, ink, t.Space(9))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(row.title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(row.note).Style(style.FontSize(t.Rem(0.75)), style.Wrap(true), style.Width(style.Fill))
					})
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					track(*row.on, b.Hovered())
				})
			})
			// TODO(mygo 1.0): this handler changes *row.on, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				*row.on = !*row.on
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("Accessibility", "toggled", "row", k, "on", *row.on)
			})
		}
		c.Key("size")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3), 0, 0, 0), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Text).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleRadioGroup).Children(func() {
				for i := range 4 {
					on := value.TextSize == i
					// TODO(mygo 1.0): .Height(t.Space(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Size, i+1)).Style(s.Grow(1), s.Basis(0), s.Height(t.Space(11)), s.Radius(t.Radius)).Checked(on))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.08), unit(on)), ui.Snappy))
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					b.Border(1, b.AnimateColor("line", t.Border.Mix(t.Accent, unit(on)), ui.Snappy))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Accent, unit(on)), ui.Snappy))
					b.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75 + 0.2*float32(i))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(o.Glyph).Style(s.FontSize(t.Rem(0.75+0.2*float32(i))), s.FontWeight(s.Bold), s.NoShrink(true))
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && !on {
						value.TextSize = i
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("Accessibility", "size", "step", i)
					}
				}
			})
			sample := ui.Text(o.Sample).Style(s.Width(s.Fill))
			// TODO(mygo 1.0): .FontSize is an attribute now: put s.FontSize(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			sample.FontSize(sample.AnimateTo("size", t.Rem(0.8+0.15*float32(value.TextSize)), ui.Smooth))
		})
	})
	return root
}
