package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// XPBarOptions word the bar; XP takes earned and needed.
type XPBarOptions struct{ Level, XP, Up string }

// XPBar shows level progress; a new level plays Success.
func XPBar(level int, xp, need int64, o XPBarOptions) ui.Element {
	c := ui.Current()
	def(&o.Level, "Level %d")
	if level < 1 || need <= 0 || xp < 0 || xp >= need {
		panic(fmt.Sprintf("game: XPBar %q needs a level of 1 or more and 0 <= xp < need", fmt.Sprintf(o.Level, level)))
	}
	def(&o.XP, "%s / %s XP")
	def(&o.Up, "Level up!")
	t := c.Theme()
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4))).Role(ui.RoleMeter).
		Label(fmt.Sprintf(o.Level, level))
	last := ui.NewSignal[int](level)
	upAt := ui.NewSignal(time.Time{})
	now := c.Now()
	if level > last.Peek() {
		*upAt = now
		sound.Play(sound.Success)
		kit.Log("XPBar", "levelled", "level", level)
	}
	last.Set(level)
	fresh := !upAt.IsZero() && now.Sub(*upAt) < 2*time.Second
	if fresh {
		c.After(2*time.Second - now.Sub(*upAt))
	}
	root.Children(func() {
		badge := ui.Box().Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Warning.Alpha(0.15)), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.
			Warning), s.TextColor(t.Warning.Mix(t.Text, 0.3))).Key(level)
		kit.Arrive(badge, s.Transform{Scale: 0.5, Rotate: -30}, 0).Children(func() {
			kit.Numeric(fmt.Sprint(level)).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(9)), s.SingleLine(true))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.Textf(o.Level, level).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
				up := kit.Chip(o.Up, s.Palette.Warning).Key("up")
				up.Style(ui.LiveOpacity(up.AnimateTo("shown", unit(fresh), ui.Smooth)))
				kit.Muted(fmt.Sprintf(o.XP, number(xp), number(need))).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.Grow(1), s.MinWidth(0), s.TextAlign(s.End), s.SingleLine(true))
			})
			// Each level gets a fresh bar that grows from empty.
			meter(float32(float64(xp)/float64(need)), s.Palette.Warning).Style(s.Height(t.Space(2.5))).Key(level)
		})
	})
	return root
}
