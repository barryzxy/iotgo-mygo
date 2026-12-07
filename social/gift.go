package social

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GiftData is one gift and sent count.
type GiftData struct {
	ID, Name, Icon string
	Count          int
}

// GiftOptions word the send hint; Count formats the grouped total.
type GiftOptions struct{ Send, Count string }

// Gift sends gifts with counts; cue Pop.
func Gift(gifts *[]GiftData, selected *int, o GiftOptions) ui.Element {
	c := ui.Current()
	if gifts == nil || len(*gifts) == 0 || selected == nil || *selected < -1 || *selected >= len(*gifts) {
		panic("social: Gift needs gifts and selection")
	}
	ids := make([]string, len(*gifts))
	for i, gift := range *gifts {
		if gift.Name == "" || gift.Icon == "" || gift.Count < 0 {
			panic(fmt.Sprintf("social: Gift %q needs a name, icon and count", gift.ID))
		}
		ids[i] = gift.ID
	}
	unique("Gift", ids)
	def(&o.Send, "Send")
	def(&o.Count, "×%s")
	t := c.Theme()
	inks := []s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Accent, s.Palette.Success}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, gift := range *gifts {
			ink := inks[i%len(inks)]
			on := *selected == i
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(gift.ID)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(gift.Name).Style(s.Direction(s.Vertical), s.Gap(t.Space(1)), s.Align(s.Center), s.MinWidth(0), s.Padding(t.Space(3), t.Space(2)), s.Radius(t.Radius*1.5)).Checked(on).Disabled(gift.Count == math.MaxInt))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			hover := unit(b.Hovered())
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(b.AnimateColor("bg", t.Background.Mix(ink.Alpha(0.08), max(hover, unit(on))), ui.Snappy))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			b.Border(1, b.AnimateColor("line", t.Border.Mix(ink, unit(on)), ui.Snappy))
			kit.Stagger(root, b, i).Children(func() {
				c.Key(gift.Count)
				// TODO(mygo 1.0): .Background(ink.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				tile := ui.Box().Size(t.Space(11), t.Space(11)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.14)), s.TextColor(ink))
				kit.Arrive(tile, s.Transform{Scale: 1.35, Rotate: -12}, 0).Children(func() { glyph(gift.Icon, 22) })
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(gift.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.TextAlign(s.Center))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Count, number(gift.Count))).Style(s.FontSize(t.Rem(0.72)), s.TextColor(ink), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.TextAlign(s.Center))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Send).Style(s.FontSize(t.Rem(0.68)), s.NoShrink(true))
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if b.Clicked() && gift.Count < math.MaxInt {
				(*gifts)[i].Count++
				*selected = i
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("Gift", "sent", "index", i, "count", (*gifts)[i].Count)
			}
		}
	})
	return root
}
