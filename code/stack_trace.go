package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StackTraceOptions word the toggle, "%d" taking the count.
type StackTraceOptions struct {
	More, Less string
}

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
var frameFold = ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Collapse: true}, Exit: &ui.Motion{Collapse: true}}

// StackTrace shows an error over frames; open shows library frames.
func StackTrace(message string, list []StackFrame, open *bool, o StackTraceOptions) ui.Element {
	c := ui.Current()
	if message == "" || len(list) == 0 || open == nil {
		panic(fmt.Sprintf("code: StackTrace %q needs a message, frames and open", message))
	}
	frames("StackTrace", list)
	def(&o.More, "Show %d library frames")
	def(&o.Less, "Hide library frames")
	// Closed, app frames show; without any, the first does.
	app := slices.ContainsFunc(list, func(f StackFrame) bool { return f.App })
	closed := func(i int) bool { return list[i].App || !app && i == 0 }
	hidden := 0
	for i := range list {
		if !closed(i) {
			hidden++
		}
	}
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Role(ui.RoleGroup).Label(message)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	var toggle ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Danger.Alpha(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2.5), t.Space(3)), s.Background(s.Palette.Danger.Alpha(0.08)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Icon(icon.Must("circle-x")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.NoShrink(true), s.TextColor(s.Palette.Danger))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(message).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger), s.Grow(1), s.MinWidth(0))
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0)).Children(func() {
			for i, f := range list {
				if !*open && !closed(i) {
					continue
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3))).Transition(frameFold)
				kit.Stagger(root, row, i).Children(func() { frameRow(f) })
			}
		})
		if hidden > 0 {
			label := fmt.Sprintf(o.More, hidden)
			if *open {
				label = o.Less
			}
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			toggle = kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(3)), s.BorderColor(s.Palette.
				Border), s.BorderWidth(1, 0, 0, 0)))
			toggle.Background(toggle.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(toggle.Hovered())), ui.Snappy)).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ch := ui.Icon(icon.Must("chevron-right")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					ch.Rotate(90 * ch.AnimateTo("turn", unit(*open), ui.Snappy))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(label).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			})
		}
	})
	if hidden > 0 && toggle.Clicked() {
		*open = !*open
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("StackTrace", "open", *open, "frames", len(list))
	}
	return root
}

// frameRow shows a frame: package, name, file and line.
func frameRow(f StackFrame) {
	c := ui.Current()
	t := c.Theme()
	dot := s.Palette.Border
	if f.App {
		dot = s.Palette.Accent
	}
	ui.Box().Size(t.Space(1.5), t.Space(1.5)).Style(s.NoShrink(true), s.Radius(999), s.Background(dot))
	pkg, name := splitFunc(f.Func)
	ui.Row().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(pkg).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		fn := ui.Text(name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		if f.App {
			// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
			fn.Bold()
		} else {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			fn.TextColor(s.Palette.TextMuted)
		}
	})
	// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	kit.Muted(fmt.Sprintf("%s:%d", f.File, f.Line)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.NoShrink(true))
}

// splitFunc cuts "net/http.(*conn).serve" after its package.
func splitFunc(fn string) (pkg, name string) {
	slash := strings.LastIndex(fn, "/") + 1
	if dot := strings.Index(fn[slash:], "."); dot >= 0 {
		return fn[:slash+dot+1], fn[slash+dot+1:]
	}
	return "", fn
}
