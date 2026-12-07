package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChecksOptions word the tally and a running check.
type ChecksOptions struct {
	Passing, Running string
}

// Checks lists CI checks with spinners, results and run times.
func Checks(label string, checks []Check, o ChecksOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(checks) == 0 {
		panic(fmt.Sprintf("code: Checks %q needs a label and checks", label))
	}
	seen := map[string]bool{}
	for _, k := range checks {
		checkOne("Checks", k)
		if seen[k.Name] {
			panic(fmt.Sprintf("code: Checks %q needs unique names", label))
		}
		seen[k.Name] = true
	}
	def(&o.Passing, "%d of %d passing")
	def(&o.Running, "Running…")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleList).Label(label)
	root.Children(func() {
		kit.CardHead("shield-check", label, func() { checkTally(checks, o.Passing) })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).Children(func() {
			for i, k := range checks {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(k.Name)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).
					Role(ui.RoleListItem).Label(k.Name)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				row.Background(row.AnimateColor("bg", s.Palette.Danger.Alpha(0.06*unit(k.State == CheckFail)), ui.Snappy))
				kit.Stagger(root, row, i).Children(func() {
					// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					switch k.State {
					case CheckPending:
						e := ui.Icon(iconSpin).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.Warning))
						// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
						e.Rotate(e.Loop("spin", 1200*time.Millisecond, ui.Linear) * 360)
					case CheckPass:
						ui.Icon(iconCheckCircle).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.Success)).ContentTransition(ui.ContentTransition{})
					case CheckFail:
						ui.Icon(iconXCircle).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.Danger)).ContentTransition(ui.ContentTransition{})
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(k.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					when := o.Running
					if k.State != CheckPending {
						when = took(k.Duration)
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(when).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
				})
			}
		})
	})
	return root
}
