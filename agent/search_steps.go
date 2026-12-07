package agent

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SearchStep is one phase of a SearchSteps list.
type SearchStep struct {
	Label, Detail string
	Count         int
	State         StepState
}

// SearchSteps shows search phases; the running one spins.
func SearchSteps(label string, steps []SearchStep) ui.Element {
	c := ui.Current()
	if label == "" || len(steps) == 0 {
		panic(fmt.Sprintf("agent: SearchSteps %q needs a label and steps", label))
	}
	seen := map[string]bool{}
	for _, s := range steps {
		if s.Label == "" || seen[s.Label] || s.Count < 0 || s.State > StepFailed {
			panic(fmt.Sprintf("agent: SearchSteps %q step %q needs a unique label, a count and a known state", label, s.Label))
		}
		seen[s.Label] = true
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(1.5)), style.Align(style.Center)).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		for i, s := range steps {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(s.Label)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() { searchStep(i, s) })
		}
	})
}

// searchStep draws one phase pill, after a rule unless first.
func searchStep(i int, s SearchStep) {
	c := ui.Current()
	t := c.Theme()
	if i > 0 {
		ui.Box().Size(t.Space(4), 1).Style(style.Background(style.Palette.Border))
	}
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	pill := ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(2.5), t.Space(1), t.Space(1.5)), style.Radius(999)).Role(ui.RoleListItem).Label(s.Label)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(pill, style.Transform{X: -t.Space(2)}, time.Duration(i)*60*time.Millisecond)
	on := s.State == StepRunning
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	pill.Background(pill.AnimateColor("bg", t.Surface.Mix(style.Palette.Accent.Alpha(0.12), unit(on)), ui.Snappy))
	pill.Children(func() {
		mark(s.State)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		text := ui.Text(s.Label).Style(style.FontSize(t.Rem(0.85)), style.NoShrink(true))
		if !on {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			text.TextColor(style.Palette.TextMuted)
		}
		if s.Count > 0 {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(strconv.Itoa(s.Count)).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Accent), style.Padding(0, t.Space(1.5)), style.Radius(999), style.Background(style.Palette.Accent.Alpha(0.12)))
		}
		if s.Detail != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(s.Detail).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
		}
	})
}
