package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HashtagOptions format the grouped post count.
type HashtagOptions struct{ Posts string }

// Hashtag opens a tag chip with count; cue Tap.
func Hashtag(tag string, count int, opened *bool, o HashtagOptions) ui.Element {
	c := ui.Current()
	if tag == "" || count < 0 || opened == nil {
		panic(fmt.Sprintf("social: Hashtag %q needs a count and state", tag))
	}
	def(&o.Posts, "%s posts")
	t := ui.Untrack(c.Theme)
	on := ptrBool(opened)
	hovered := ui.NewSignal(false)
	root := ui.Row().Style(s.Width(s.Fill))
	//// The row's width is only known once it has been laid out, so
	//// the two shares are read in the binding each frame; Settle asks for
	//// the frame that follows a width change, which is what lets the bounds
	//// catch up with the room.
	room := func() float32 { return root.LayoutBounds().W }
	kit.Settle(root, []float32{room()}, func() []float32 { return []float32{root.LayoutBounds().W} })
	// The count takes two fifths at most.
	counted := func() float32 { return room() * 0.4 }
	named := func() float32 { return max(0, room()-counted()-t.Space(14)) }
	root.Children(func() {
		chip := kit.Press(ui.ButtonBase().Label(tag).Style(s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3), t.Space(1), t.Space(1)), s.Radius(999)).Checked(on))
		chip.OnHover(hovered.Set)
		// Hover and the opened state both lift the wash, so the animated color reads
		// the two signals each frame instead of mixing values frozen at build time.
		chip.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return s.Palette.Accent.Alpha(0.08).Mix(s.Palette.Accent.Alpha(0.16), max(unit(hovered.Get()), unit(on.Get())))
		}, ui.Snappy).Get))
		kit.Arrive(chip, s.Transform{Scale: 0.9}, 0).Children(func() {
			ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).Children(func() {
				glyph("hash", 14)
			})
			ui.Text(tag).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.NoShrink(true), s.MaxWidth(named), s.SingleLine(true))
			kit.Numeric(fmt.Sprintf(o.Posts, number(count))).Style(s.FontSize(t.Rem(0.78)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.MaxWidth(counted), s.SingleLine(true))
		})
		chip.OnClick(func() {
			on.Set(true)
			sound.Play(sound.Tap)
			kit.Log("Hashtag", "opened", "count", count)
		})
	})
	return root
}
