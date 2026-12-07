package agent

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Memory is one remembered fact.
type Memory struct {
	Fact, Saved string
}

// MemoriesOptions tune a Memories list.
type MemoriesOptions struct {
	Count, Empty, Remove string
}

// Memories lists remembered facts with delete.
func Memories(label string, facts *[]Memory, o MemoriesOptions) ui.Element {
	c := ui.Current()
	if label == "" || facts == nil {
		panic(fmt.Sprintf("agent: Memories %q needs a label and facts", label))
	}
	seen := map[string]bool{}
	for _, m := range *facts {
		if m.Fact == "" || seen[m.Fact] {
			panic(fmt.Sprintf("agent: Memories %q facts must be unique and not empty", label))
		}
		seen[m.Fact] = true
	}
	def(&o.Count, "%d remembered")
	def(&o.Empty, "Nothing remembered yet")
	def(&o.Remove, "Forget")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Role(ui.RoleList).Label(label)
	delAt := -1
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, 0, t.Space(1), 0)).Children(func() {
			tile("brain", s.Palette.Accent, t.Space(7))
			ui.Text(label).Style(s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Count, len(*facts))).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted)).
				ContentTransition(ui.ContentTransition{})
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(*facts) == 0 {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			empty := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(5)))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(empty, s.Transform{}, 0).Children(func() {
				ui.Icon(icon.Must("brain")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.TextMuted))
				kit.Muted(o.Empty)
			})
			return
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, m := range *facts {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(m.Fact)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).
				Transition(ui.ElementTransition{Animation: &ui.Snappy, Exit: &ui.Motion{Collapse: true}})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{Y: t.Space(1)}, time.Duration(i)*30*time.Millisecond)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			row.Background(row.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(row.Hovered())), ui.Snappy))
			var del ui.Element
			row.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
					ui.Text(m.Fact)
					if m.Saved != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(m.Saved).Style(s.FontSize(t.Rem(0.75)))
					}
				})
				del = kit.Press(ui.ButtonBase().Label(o.Remove+" "+m.Fact).Tooltip(o.Remove).Size(t.Space(7), t.Space(7)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				del.Style(ui.LiveOpacity(del.AnimateTo("show", max(unit(row.Hovered()), unit(del.Focused()), 0.45), ui.Snappy)))
				del.Background(del.AnimateColor("bg", s.Palette.Danger.Alpha(0.12*unit(del.Hovered())), ui.Snappy)).
					TextColor(del.AnimateColor("ink", t.TextMuted.Mix(t.Danger, unit(del.Hovered())), ui.Snappy)).
					Children(func() { ui.Icon(icon.Must("trash-2")).Size(theme.IconSizePx, theme.IconSizePx) })
			})
			if del.Clicked() {
				delAt = i
			}
		}
	})
	if delAt >= 0 {
		*facts = slices.Delete(slices.Clone(*facts), delAt, delAt+1)
		root.SetChanged()
		sound.Play(sound.Delete)
		kit.Log("Memories", "forgot", "left", len(*facts))
	}
	return root
}
