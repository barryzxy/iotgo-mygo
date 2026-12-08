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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(1.5)), style.Align(style.Center)).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		for i, s := range steps {
			ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() { searchStep(i, s) }).Key(s.Label)
		}
	})
}

// searchStep draws one phase pill, after a rule unless first.
func searchStep(i int, s SearchStep) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	if i > 0 {
		ui.Box().Style(style.Width(t.Space(4)), style.Height(1)).Style(style.Background(style.Palette.Border))
	}
	pill := ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(2.5), t.Space(1), t.Space(1.5)), style.Radius(999)).Role(ui.RoleListItem).Label(s.Label)
	kit.Arrive(pill, style.Transform{X: -t.Space(2)}, time.Duration(i)*60*time.Millisecond)
	on := s.State == StepRunning
	// Palette tokens mix as black: resolve the accent before the wash mixes it.
	pill.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Surface.Mix(t.Resolve(style.Palette.Accent).Alpha(0.12), unit(on)) }, ui.Snappy).Get))
	pill.Children(func() {
		mark(s.State)
		text := ui.Text(s.Label).Style(style.FontSize(t.Rem(0.85)), style.NoShrink(true))
		if !on {
			text.Style(style.TextColor(style.Palette.TextMuted))
		}
		if s.Count > 0 {
			kit.Numeric(strconv.Itoa(s.Count)).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Accent), style.Padding(0, t.Space(1.5)), style.Radius(999), style.Background(style.Palette.Accent.Alpha(0.12)))
		}
		if s.Detail != "" {
			kit.Muted(s.Detail).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
		}
	})
}
