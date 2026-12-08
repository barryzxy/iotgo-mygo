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
func TokenCount(used func() int, limit int, o TokenCountOptions) ui.Element {
	c := ui.Current()
	u := used()
	if u < 0 || limit <= 0 || u > exact || limit > exact {
		panic(fmt.Sprintf("agent: TokenCount needs counts from 0 to 2^53, got %d of %d", u, limit))
	}
	def(&o.Label, "Tokens")
	def(&o.Left, "%d left")
	def(&o.Over, "%d over")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleMeter).Label(o.Label)
	ugen := extGen(used)
	return root.Children(func() {
		ui.DynamicOn(ugen.Get, func(int) {
			u := used()
			share := float64(u) / float64(limit)
			ink := meterInk(share)
			root.Range(0, float64(limit), float64(min(u, limit)))
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
				ui.Box().Style(s.Grow(1))
				n := typography.Number(float64(u)).Style(s.FontWeight(s.Bold))
				n.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Danger, unit(u > limit)) }, ui.Snappy).Get))
				kit.Muted("/").Style(s.FontSize(t.Rem(0.8)))
				typography.Number(float64(limit)).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.8)))
			})
			bar("used", share, ink)
			note := fmt.Sprintf(o.Left, limit-u)
			if u > limit {
				note = fmt.Sprintf(o.Over, u-limit)
			}
			kit.Numeric(note).Style(s.FontSize(t.Rem(0.75)), s.TextColor(ink)).ContentTransition(ui.ContentTransition{})
		})
	})
}
