package mail

import (
	"fmt"
	"net/mail"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecipientsOptions word the groups; Remove formats each chip's label.
type RecipientsOptions struct{ To, Cc, Bcc, Remove string }

// Recipients edits To, Cc, and Bcc chips; cue Pop.
func Recipients(to, cc, bcc *[]string, o RecipientsOptions) ui.Element {
	c := ui.Current()
	if to == nil || cc == nil || bcc == nil {
		panic("mail: Recipients needs all groups")
	}
	def(&o.To, "To")
	def(&o.Cc, "Cc")
	def(&o.Bcc, "Bcc")
	def(&o.Remove, "Remove %s")
	groups := []struct {
		label  string
		people *ui.Signal[[]string]
	}{{o.To, ptrSlice(to, "to")}, {o.Cc, ptrSlice(cc, "cc")}, {o.Bcc, ptrSlice(bcc, "bcc")}}
	for _, group := range groups {
		for _, address := range group.people.Peek() {
			if _, err := mail.ParseAddress(address); err != nil {
				panic(fmt.Sprintf("mail: Recipients %s has an invalid address %q", group.label, address))
			}
		}
		unique("Recipients", group.people.Peek())
	}
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		for i, group := range groups {
			line := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3))).Key(i)
			if i < len(groups)-1 {
				line.Style(s.BorderWidth(0, 0, 1, 0)).Style(s.BorderColor(s.Palette.Border))
			}
			line.Children(func() {
				kit.Muted(group.label).Style(s.FontSize(t.Rem(0.8)), s.Width(t.Space(10)), s.NoShrink(true))
				chips := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Wrap(true), s.Gap(t.Space(1.5)))
				// The chips' room comes from the group's laid-out width, which is
				// 0 while the view assembles: room is measured again on the first
				// paint and the bound MaxWidth below follows it.
				room := ui.NewSignal(chips.LayoutBounds().W)
				kit.Settle(chips, []float32{room.Peek()}, func() []float32 {
					room.Set(chips.LayoutBounds().W)
					return []float32{room.Peek()}
				})
				// Avatar, cross, padding and gaps around the address.
				text := func() float32 { return min(t.Space(52), max(0, room.Get()-t.Space(10)-12)) }
				chips.Children(func() {
					// The chips are made once: a removal writes the mirror and marks
					// the root changed, so read it once on purpose rather than follow
					// it here.
					for _, address := range group.people.Peek() {
						chip := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Remove, address)).Style(s.Padding(t.Space(0.5), t.Space(1.5), t.Space(0.5), t.Space(0.5)), s.Radius(999), s.NoShrink(true))).Key(address)
						chipHot := kit.Hover(chip)

						chip.Style(s.Background(ui.AnimateColorTo(func() s.Color {
							return t.SurfaceHover.Mix(s.Palette.Danger.Alpha(0.14), unit(chipHot.Get()))
						}, ui.Snappy).Get))
						chip.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Danger, unit(chipHot.Get())) }, ui.Snappy).Get))
						kit.Arrive(chip, s.Transform{Scale: 0.8}, 0).Children(func() {
							ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								avatar(address, 5)
								ui.Text(address).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true), s.MaxWidth(text), s.SingleLine(true))
								glyph("x", 12)
							})
						})
						// The chip removes itself here rather than through a note the
						// next pass reads: the view assembles once, so a removal kept
						// for later would never come.
						kit.Click(chip, sound.Pop, func() {
							// The mirror now follows the host, so the group can be
							// reordered under a chip that was made once. Its place
							// names the address that sat there at assembly, not the
							// one there now: drop the address this chip shows, and
							// let unique's promise stand for it being the only one.
							people := group.people.Peek()
							next := slices.DeleteFunc(slices.Clone(people), func(v string) bool { return v == address })
							if len(next) == len(people) {
								return
							}
							group.people.Set(next)
							root.SetChanged()
							kit.Log("Recipients", "removed", "group", i, "count", len(next))
						})
					}
				})
			})
		}
	})
	return root
}
