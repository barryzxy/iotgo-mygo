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
		people *[]string
	}{{o.To, to}, {o.Cc, cc}, {o.Bcc, bcc}}
	for _, group := range groups {
		for _, address := range *group.people {
			if _, err := mail.ParseAddress(address); err != nil {
				panic(fmt.Sprintf("mail: Recipients %s has an invalid address %q", group.label, address))
			}
		}
		unique("Recipients", *group.people)
	}
	t := c.Theme()
	root := card()
	removeGroup, removeAt := -1, -1
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, group := range groups {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			line := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)))
			if i < len(groups)-1 {
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				line.BorderWidth(0, 0, 1, 0).BorderColor(s.Palette.Border)
			}
			line.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(group.label).Style(s.FontSize(t.Rem(0.8)), s.Width(t.Space(10)), s.NoShrink(true))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				chips := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Wrap(true), s.Gap(t.Space(1.5)))
				room := chips.LayoutBounds().W
				kit.Settle(chips, []float32{room}, func() []float32 { return []float32{chips.LayoutBounds().W} })
				// Avatar, cross, padding and gaps around the address.
				text := min(t.Space(52), max(0, room-t.Space(10)-12))
				chips.Children(func() {
					for j, address := range *group.people {
						c.Key(address)
						// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						chip := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Remove, address)).Style(s.Padding(t.Space(0.5), t.Space(1.5), t.Space(0.5), t.Space(0.5)), s.Radius(999), s.NoShrink(true)))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						chip.Background(chip.AnimateColor("bg", t.SurfaceHover.Mix(s.Palette.Danger.Alpha(0.14), unit(chip.Hovered())), ui.Snappy))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						chip.TextColor(chip.AnimateColor("ink", t.Text.Mix(t.Danger, unit(chip.Hovered())), ui.Snappy))
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(chip, s.Transform{Scale: 0.8}, 0).Children(func() {
							// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								avatar(address, 5)
								// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .MaxWidth(text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(address).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true), s.MaxWidth(text), s.SingleLine(true))
								glyph("x", 12)
							})
						})
						// TODO(mygo 1.0): this handler changes removeGroup, removeAt, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						chip.OnClick(func() {
							removeGroup, removeAt = i, j
						})
					}
				})
			})
		}
	})
	if removeAt >= 0 {
		people := groups[removeGroup].people
		*people = slices.Delete(*people, removeAt, removeAt+1)
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("Recipients", "removed", "group", removeGroup, "count", len(*people))
	}
	return root
}
