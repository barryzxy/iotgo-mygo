package code

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GutterOptions word each line's toggle, "%d" taking the line.
type GutterOptions struct {
	Toggle string
}

// Gutter shows code whose line numbers toggle breakpoints.
func Gutter(lang, code string, breakpoints *[]int, o GutterOptions) ui.Element {
	c := ui.Current()
	if code == "" || breakpoints == nil {
		panic("code: Gutter needs code and breakpoints")
	}
	lines := linesOf(code)
	for _, b := range *breakpoints {
		if b < 1 || b > len(lines) {
			panic(fmt.Sprintf("code: Gutter breakpoints must be lines from 1 to %d", len(lines)))
		}
	}
	def(&o.Toggle, "Breakpoint on line %d")
	t := c.Theme()
	digits := float32(len(strconv.Itoa(len(lines))))
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Padding(t.Space(2), 0)).
		Role(ui.RoleGroup).Label(lang)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{}, 0)
	h := newHighlighter(lang)
	state := uint64(0)
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, line := range lines {
			n := i + 1
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(n)
			var spans []ui.Span
			spans, state = h.line(state, line)
			on := slices.Contains(*breakpoints, n)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(3), 0, t.Space(1)))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(0.1 * unit(on)) }, ui.Snappy).Get))
			row.Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(2*digits + 6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Toggle, n)).Checked(on).Style(s.Width(t.Space(2*digits+6)), s.NoShrink(true), s.Padding(0, t.Space(1)), s.Radius(t.Radius)))
				b.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						dot := ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999))
						// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
						k := dot.AnimateTo("on", unit(on), ui.Bouncy)
						// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(max(unit(on), 0.35*unit(b.Hovered()))) }, ui.Snappy).Get)).Style(s.ScaleX(0.6+0.4*k), s.ScaleY(0.6+0.4*k))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						num := kit.Numeric(strconv.Itoa(n)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.TextAlign(s.End))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						num.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return s.Palette.TextMuted.Alpha(0.7).Mix(t.Danger, unit(on)) }, ui.Snappy).Get))
					})
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Spans(spans).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.LineHeight(1.6), s.Grow(1), s.MinWidth(0), s.Wrap(true))
				// TODO(mygo 1.0): this handler changes *breakpoints, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					if on {
						*breakpoints = slices.DeleteFunc(slices.Clone(*breakpoints), func(v int) bool { return v == n })
					} else {
						*breakpoints = append(slices.Clone(*breakpoints), n)
					}
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("Gutter", "breakpoints", "count", len(*breakpoints))
				})
			})
		}
	})
	return root
}
