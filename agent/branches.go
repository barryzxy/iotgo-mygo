package agent

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BranchesOptions word the position and buttons.
type BranchesOptions struct {
	Format      string
	Back, Forth string
}

// Branches switches between answers with a position.
func Branches(current *int, total int, o BranchesOptions) (root, back, forth ui.Element) {
	c := ui.Current()
	if current == nil || total < 1 || *current < 1 || *current > total {
		panic(fmt.Sprintf("agent: Branches needs a position from 1 to %d", total))
	}
	def(&o.Format, "%d / %d")
	def(&o.Back, "Previous")
	def(&o.Forth, "Next")
	t := ui.Untrack(c.Theme)
	backGlyph, forthGlyph := ends()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleGroup).
		Label(fmt.Sprintf(o.Format, *current, total))
	root.Children(func() {
		back = round(o.Back, backGlyph).Disabled(*current == 1)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(fmt.Sprintf(o.Format, *current, total)).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.TextMuted))
		forth = round(o.Forth, forthGlyph).Disabled(*current == total)
	})
	turn := func(d int) {
		*current += d
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Branches", "at", "index", *current)
	}
	back.OnClick(func() {
		if *current > 1 {
			turn(-1)
		}
	})
	forth.OnClick(func() {
		if *current < total {
			turn(1)
		}
	})
	return root, back, forth
}
