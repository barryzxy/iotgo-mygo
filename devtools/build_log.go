package devtools

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BuildStep is one build stage with its output.
type BuildStep struct {
	Name     string
	State    StepState
	Duration time.Duration
	Lines    []string
}

// BuildLogOptions word the panel.
type BuildLogOptions struct{ Title, Running, Passed, Failed string }

// BuildLog shows timed build steps; folds report changes; cue Toggle.
func BuildLog(steps []BuildStep, o BuildLogOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Build")
	if len(steps) == 0 {
		panic(fmt.Sprintf("devtools: BuildLog %q needs steps", o.Title))
	}
	names := make([]string, len(steps))
	var total time.Duration
	failed, busy := false, false
	for i, s := range steps {
		if s.State < StepPending || s.State > StepFailed || s.Duration < 0 {
			panic(fmt.Sprintf("devtools: BuildLog %q needs a state and a non-negative time", s.Name))
		}
		if s.Duration > math.MaxInt64-total {
			panic(fmt.Sprintf("devtools: BuildLog %q total time overflows", o.Title))
		}
		total += s.Duration
		failed = failed || s.State == StepFailed
		busy = busy || s.State == StepRunning || s.State == StepPending
		names[i] = s.Name
	}
	unique("BuildLog", names)
	def(&o.Running, "Running")
	def(&o.Passed, "Passed")
	def(&o.Failed, "Failed")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() map[string]bool { return map[string]bool{} })
	root.Children(func() {
		kit.CardHead("hammer", o.Title, func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(took(total)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.7)), style.NoShrink(true))
			switch {
			case failed:
				kit.Chip(o.Failed, style.Palette.Danger)
			case busy:
				kit.Chip(o.Running, style.Palette.Accent)
			default:
				kit.Chip(o.Passed, style.Palette.Success)
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, s := range steps {
				shown, set := (*open)[s.Name]
				if !set {
					shown = s.State == StepFailed
				}
				shown = shown && len(s.Lines) > 0
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(s.Name)
				step := ui.Column().Style(style.Width(style.Fill))
				kit.Stagger(list, step, i).Children(func() {
					head := func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
							// TODO(mygo 1.0): .Opacity(unit(len(s.Lines) > 0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							chev := glyph("chevron-right", 14).Style(style.TextColor(style.Palette.TextMuted), style.Opacity(unit(len(s.Lines) > 0)))
							// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
							// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
							chev.Rotate(90 * chev.AnimateTo("turn", unit(shown), ui.Snappy))
							stepMark(s.State)
							ink := style.Palette.Text
							if s.State == StepFailed {
								ink = style.Palette.Danger
							}
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(s.Name).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.TextColor(ink), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
							if s.State != StepPending {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Numeric(took(s.Duration)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.7)), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
							}
						})
					}
					if len(s.Lines) == 0 {
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(2))).Children(head)
						return
					}
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(s.Name).Style(style.Width(style.Fill), style.Padding(t.Space(2)), style.Radius(t.Radius)).Expanded(shown))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
					b.Children(head)
					// TODO(mygo 1.0): this handler changes (*open)[s.Name], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						(*open)[s.Name] = !shown
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("BuildLog", "toggled", "index", i, "open", !shown)
					})
					layout.Collapse(shown, func() { buildLines(s.Lines) })
				})
			}
		})
	})
	return root
}

// buildLines is numbered build output.
func buildLines(lines []string) {
	c := ui.Current()
	t := c.Theme()
	// Padding indents; a margin beside FillWidth overflows.
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(style.Width(style.Fill), style.Padding(0, 0, t.Space(1.5), t.Space(7))).Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(style.Palette.SurfaceHover.Alpha(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(2.5)), style.Radius(t.Radius), style.Background(style.Palette.SurfaceHover.Alpha(0.7))).Children(func() {
			for i, l := range lines {
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Width(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(strconv.Itoa(i+1)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.68)), style.Width(t.Space(6)), style.NoShrink(true), style.TextAlign(style.End))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(l).Style(style.Font("monospace"), style.FontSize(t.Rem(0.7)), style.Grow(1), style.MinWidth(0))
				})
			}
		})
	})
}
