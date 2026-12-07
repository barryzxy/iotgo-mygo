package social

import (
	"fmt"
	"math"
	"time"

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

// GiftOptions word the send hint; Count formats the grouped count.
type GiftOptions struct{ Send, Count string }

// giftBurstFrames is the tile's pop as a gift leaves: up to 1.35 and back.
var giftBurstFrames = []ui.Keyframe{
	{At: 0, Value: 1},
	{At: 90 * time.Millisecond, Value: 1.35},
	{At: 220 * time.Millisecond, Value: 1},
}

// Gift sends gifts with counts; cue Pop.
//
// The tray is made once from the gifts it opened with: tiles mirror the count of the
// slot they were built for, so a caller who reorders or appends to the slice has to
// make the tray again for the tiles and the selection index to agree with it.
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
	locale := localeNow()
	inks := []s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Accent, s.Palette.Success}
	root := ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	sel := ptrInt(selected)
	root.Children(func() {
		for i := range *gifts {
			ink := inks[i%len(inks)]
			// The count lives in the caller's slice, so mirror that one field; a
			// button's face then follows the signal while the slice keeps the value.
			gift := &(*gifts)[i]
			count := ptrInt(&gift.Count)
			hovered := ui.NewSignal(false)
			burst := ui.Keyframes(giftBurstFrames)
			// Hover and the picked gift both wash the tile, so one animated color
			// reads the two instead of mixing values frozen at build time.
			on := func() bool { return sel.Get() == i }
			b := kit.Press(ui.ButtonBase().Label(gift.Name).Style(s.Direction(s.Vertical), s.Gap(t.Space(1)), s.Align(s.Center), s.MinWidth(0), s.Padding(t.Space(3), t.Space(2)), s.Radius(t.Radius*1.5)).Checked(on).
				Disabled(func() bool { return count.Get() == math.MaxInt })).Key(gift.ID)
			b.OnHover(hovered.Set)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(ink.Alpha(0.08), max(unit(hovered.Get()), unit(on()))) }, ui.Snappy).Get))
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink, unit(on())) }, ui.Snappy).Get))
			kit.Stagger(root, b, i).Children(func() {
				// The tile arrives when the tray is made and bursts on every send after
				// that, which is what remounting it on the count used to do.
				tile := ui.Box().Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.14)), s.TextColor(ink),
					s.ScaleX(func() float32 { return burst.Get() }), s.ScaleY(func() float32 { return burst.Get() }))
				kit.Arrive(tile, s.Transform{Scale: 1.35, Rotate: -12}, 0).Children(func() { glyph(gift.Icon, 22) })
				ui.Text(gift.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.TextAlign(s.Center))
				kit.Numeric(func() string { return fmt.Sprintf(o.Count, grouped(locale, count.Get())) }).Style(s.FontSize(t.Rem(0.72)), s.TextColor(ink), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.TextAlign(s.Center))
				kit.Muted(o.Send).Style(s.FontSize(t.Rem(0.68)), s.NoShrink(true))
			})
			b.OnClick(func() {
				if count.Get() >= math.MaxInt {
					return
				}
				count.Set(count.Get() + 1)
				sel.Set(i)
				burst.Play(giftBurstFrames)
				sound.Play(sound.Pop)
				kit.Log("Gift", "sent", "index", i, "count", count.Get())
			})
		}
	})
	return root
}
