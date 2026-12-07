package desktop

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InspectorRow is a labeled value.
type InspectorRow struct{ Label, Value string }

// InspectorSection is a titled group of rows.
type InspectorSection struct {
	Title string
	Rows  []InspectorRow
}

// InspectorPane is folding sections of values; folds report; cue Toggle.
func InspectorPane(sections []InspectorSection) ui.Element {
	c := ui.Current()
	titles := make([]string, len(sections))
	for i, s := range sections {
		labels := make([]string, len(s.Rows))
		for j, r := range s.Rows {
			labels[j] = r.Label
		}
		if len(s.Rows) == 0 {
			panic(fmt.Sprintf("desktop: InspectorPane section %q needs rows", s.Title))
		}
		unique("InspectorPane", labels)
		titles[i] = s.Title
	}
	unique("InspectorPane", titles)
	if len(sections) == 0 {
		panic("desktop: InspectorPane needs sections")
	}
	t := c.Theme()
	root := ui.Column().Style(style.Width(style.Fill), style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 0, 1)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, style.Transform{X: t.Space(3)}, 0)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	closed := ui.Local(root, "closed", func() map[string]bool { return map[string]bool{} })
	root.Children(func() {
		for _, s := range sections {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(strconv.Quote(s.Title))
			ui.Column().Style(style.Width(style.Fill), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
				shown := !(*closed)[s.Title]
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				h := ui.ButtonBase().Label(s.Title).Expanded(shown).Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				h.Background(h.AnimateColor("bg", style.Palette.Border.Alpha(0.4*unit(h.Hovered())), ui.Snappy))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				turn := h.AnimateTo("turn", unit(shown), ui.Snappy)
				h.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
						// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
						glyph("chevron-right", 12).Style(style.TextColor(style.Palette.TextMuted)).Rotate(90 * turn)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(s.Title).Style(style.FontSize(t.Rem(0.74)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(strconv.Itoa(len(s.Rows))).Style(style.FontSize(t.Rem(0.68)), style.NoShrink(true))
					})
				})
				// TODO(mygo 1.0): this handler changes (*closed)[s.Title], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				h.OnClick(func() {
					(*closed)[s.Title] = shown
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("InspectorPane", "section", "open", !shown)
				})
				layout.Collapse(shown, func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Padding(0, t.Space(3), t.Space(3), t.Space(3))).Children(func() {
						for _, r := range s.Rows {
							c.Key(strconv.Quote(r.Label))
							// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Width(t.Space(22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(r.Label).Style(style.FontSize(t.Rem(0.74)), style.Width(t.Space(22)), style.NoShrink(true), style.SingleLine(true))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(r.Value).Style(style.Font("monospace"), style.FontSize(t.Rem(0.74)), style.Grow(1), style.MinWidth(0), style.Padding(t.Space(0.5), t.Space(1.5)), style.Radius(t.Radius*0.5), style.Background(style.Palette.
									Background), style.BorderWidth(1), style.BorderColor(style.Palette.
									Border), style.SingleLine(true))
							})
						}
					})
				})
			})
		}
	})
	return root
}
