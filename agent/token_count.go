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
			kit.Muted(o.Label).FontSize(t.Rem(0.8)).Grow(1)
			n := typography.Number(float64(used)).Bold()
			n.TextColor(n.AnimateColor("ink", t.Text.Mix(t.Danger, unit(used > limit)), ui.Snappy))
			kit.Muted("/").FontSize(t.Rem(0.8))
			typography.Number(float64(limit)).TextColor(s.Palette.TextMuted).FontSize(t.Rem(0.8))
		})
		bar("used", share, ink)
		note := fmt.Sprintf(o.Left, limit-used)
		if used > limit {
			note = fmt.Sprintf(o.Over, used-limit)
		}
		kit.Numeric(note).FontSize(t.Rem(0.75)).TextColor(ink).ContentTransition(ui.ContentTransition{})
	})
}
