package agent

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// exact is the largest count a float64 holds exactly.
const exact = 1 << 53

// TokenCountOptions tune a TokenCount.
type TokenCountOptions struct {
	Label, Left, Over string
}

// TokenCount shows tokens used of a limit; digits roll.
func TokenCount(used, limit int, o TokenCountOptions) ui.Element {
	c := ui.Current()
	if used < 0 || limit <= 0 || used > exact || limit > exact {
		panic(fmt.Sprintf("agent: TokenCount needs counts from 0 to 2^53, got %d of %d", used, limit))
	}
	def(&o.Label, "Tokens")
	def(&o.Left, "%d left")
	def(&o.Over, "%d over")
	t := c.Theme()
	share := float64(used) / float64(limit)
	ink := meterInk(share)
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleMeter).Label(o.Label).Range(0, float64(limit), float64(min(used, limit)))
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Label).Style(s.FontSize(t.Rem(0.8)), s.Grow(1))
			n := typography.Number(float64(used)).Style(s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			n.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Danger, unit(used > limit)) }, ui.Snappy).Get))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted("/").Style(s.FontSize(t.Rem(0.8)))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			typography.Number(float64(limit)).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.8)))
		})
		bar("used", share, ink)
		note := fmt.Sprintf(o.Left, limit-used)
		if used > limit {
			note = fmt.Sprintf(o.Over, used-limit)
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(note).Style(s.FontSize(t.Rem(0.75)), s.TextColor(ink)).ContentTransition(ui.ContentTransition{})
	})
}
