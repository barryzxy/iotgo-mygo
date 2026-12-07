package shop

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CartIconOptions name the cart; Items words the count aloud.
type CartIconOptions struct{ Label, Items string }

// bumpTime is how long a new count enlarges the badge.
const bumpTime = 120 * time.Millisecond

// CartIcon is a bag whose count badge rolls and bumps.
func CartIcon(count int, o CartIconOptions) ui.Element {
	c := ui.Current()
	if count < 0 {
		panic(fmt.Sprintf("shop: CartIcon count %d must not be negative", count))
	}
	def(&o.Label, "Cart")
	def(&o.Items, "%s, %d items")
	t := c.Theme()
	root := ui.Box().Style(style.Columns(style.Repeat(1, style.Fr(1))), style.AlignSelf(style.Start)).Size(t.Space(11), t.Space(11)).Role(ui.RoleGroup).Label(fmt.Sprintf(o.Items, o.Label, count))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.Local(root, "last", func() int { return count })
	bumped := ui.Local(root, "bumped", func() time.Time { return time.Time{} })
	if count != *last {
		*last = count
		*bumped = c.Now()
	}
	big := c.Now().Sub(*bumped) < bumpTime
	if big {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(bumpTime - c.Now().Sub(*bumped))
	}
	root.Children(func() {
		ui.Box().Style(style.ColumnStart(1), style.RowStart(1), style.AlignSelf(style.End), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.Surface)).Size(t.Space(10), t.Space(10)).
			Children(func() { ui.Icon(icon.Must("shopping-bag")).Size(20, 20) })
		if count == 0 {
			return
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("badge")
		// TODO(mygo 1.0): .MinWidth(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Height(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		badge := ui.Box().Style(style.ColumnStart(1), style.RowStart(1), style.AlignSelf(style.Start), style.JustifySelf(style.End), style.MinWidth(t.Space(5)), style.Height(t.Space(5)), style.Padding(0, t.Space(1.25)), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.
			Accent), style.TextColor(style.Palette.
			AccentText), style.BorderWidth(t.Space(0.5)), style.BorderColor(style.Palette.
			Background)).
			Transition(kit.Pop)
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		s := badge.AnimateTo("bump", 1+0.35*unit(big), ui.Bouncy)
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		kit.Arrive(badge.Scale(s, s), style.Transform{Scale: 0.6}, 0).Children(func() {
			label := strconv.Itoa(count)
			if count > 99 {
				label = "99+"
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(style.FontSize(t.Rem(0.65)), style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
	return root
}
