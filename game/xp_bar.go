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
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4))).Role(ui.RoleMeter).
		Label(fmt.Sprintf(o.Level, level))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.Local(root, "last", func() int { return level })
	upAt := ui.Local(root, "up", func() time.Time { return time.Time{} })
	now := c.Now()
	if level > *last {
		*upAt = now
		sound.Play(sound.Success)
		kit.Log("XPBar", "levelled", "level", level)
	}
	*last = level
	// TODO(mygo 1.0): .IsZero is not in 1.0: see docs/ui/migration.md
	fresh := !upAt.IsZero() && now.Sub(*upAt) < 2*time.Second
	if fresh {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(2*time.Second - now.Sub(*upAt))
	}
	root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(level)
		// TODO(mygo 1.0): .Background(s.Palette.Warning.Alpha(0.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(t.Warning.Mix(t.Text, 0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		badge := ui.Box().Size(t.Space(11), t.Space(11)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Warning.Alpha(0.15)), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.
			Warning), s.TextColor(t.Warning.Mix(t.Text, 0.3)))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(badge, s.Transform{Scale: 0.5, Rotate: -30}, 0).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprint(level)).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(9)), s.SingleLine(true))
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf(o.Level, level).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
				c.Key("up")
				up := kit.Chip(o.Up, s.Palette.Warning)
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				up.Style(ui.LiveOpacity(up.AnimateTo("shown", unit(fresh), ui.Smooth)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.XP, number(xp), number(need))).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.Grow(1), s.MinWidth(0), s.TextAlign(s.End), s.SingleLine(true))
			})
			// Each level gets a fresh bar that grows from empty.
			c.Key(level)
			// TODO(mygo 1.0): .Height(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			meter(float32(float64(xp)/float64(need)), s.Palette.Warning).Style(s.Height(t.Space(2.5)))
		})
	})
	return root
}
