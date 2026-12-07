package game

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Team is one side of a scoreboard.
type Team struct {
	Name  string
	Score int
}

// ScoreboardOptions word the board; Add takes a team name.
type ScoreboardOptions struct{ Period, Add, Point string }

// Scoreboard shows two scores that roll and bump; cue Pop.
func Scoreboard(teams *[2]Team, o ScoreboardOptions) ui.Element {
	c := ui.Current()
	if teams == nil {
		panic("game: Scoreboard needs two teams")
	}
	for _, tm := range teams {
		if strings.TrimSpace(tm.Name) == "" || tm.Score < 0 {
			panic(fmt.Sprintf("game: Scoreboard team %q needs a name and a score of at least 0", tm.Name))
		}
	}
	if teams[0].Name == teams[1].Name {
		panic(fmt.Sprintf("game: Scoreboard has two teams named %q", teams[0].Name))
	}
	def(&o.Add, "Add a point to %s")
	def(&o.Point, "+1")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Direction(style.Horizontal), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(5), t.Space(4))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	bumps := ui.Local(root, "bumps", func() [2]time.Time { return [2]time.Time{} })
	now := c.Now()
	root.Children(func() {
		side := func(i int) {
			tm := teams[i]
			lead := tm.Score > teams[1-i].Score
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(tm.Name)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				display.Avatar(tm.Name, nil).Size(t.Space(10), t.Space(10))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(tm.Name).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.MaxWidth(t.Space(36)), style.SingleLine(true))
				fresh := now.Sub(bumps[i]) < 120*time.Millisecond
				if fresh {
					// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
					c.After(120*time.Millisecond - now.Sub(bumps[i]))
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(2.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				n := kit.Numeric(fmt.Sprint(tm.Score)).Style(style.FontSize(t.Rem(2.6)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.TextAlign(style.Center), style.SingleLine(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				s := n.AnimateTo("bump", 1+0.25*unit(fresh), ui.Bouncy)
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				n.Scale(s, s).TextColor(n.AnimateColor("ink", t.Text.Mix(t.Accent, unit(lead)), ui.Snappy))
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Add, tm.Name)).Style(style.Padding(t.Space(1), t.Space(3.5)), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border), style.NoShrink(true)).Disabled(tm.Score == math.MaxInt))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
				b.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Point).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.NoShrink(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && tm.Score < math.MaxInt {
					teams[i].Score++
					bumps[i] = now
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("Scoreboard", "scored", "side", i, "score", teams[i].Score)
				}
			})
		}
		side(0)
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
			ui.Box().Size(t.Space(4), t.Space(0.75)).Style(style.Radius(999), style.Background(style.Palette.TextMuted))
			if o.Period != "" {
				kit.Chip(o.Period, style.Palette.Accent)
			}
		})
		side(1)
	})
	return root
}
