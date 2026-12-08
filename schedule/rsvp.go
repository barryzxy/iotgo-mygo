package schedule

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RSVPResponse is one RSVP choice.
type RSVPResponse uint8

const (
	RSVPNone RSVPResponse = iota
	Yes
	Maybe
	No
)

// RSVPOptions are the RSVP labels.
type RSVPOptions struct{ Prompt, Yes, Maybe, No string }

// RSVP selects yes, maybe, or no; cue Select.
func RSVP(response *RSVPResponse, o RSVPOptions) ui.Element {
	c := ui.Current()
	if response == nil || *response > No {
		panic("schedule: RSVP needs a valid response")
	}
	def(&o.Prompt, "Going?")
	def(&o.Yes, "Yes")
	def(&o.Maybe, "Maybe")
	def(&o.No, "No")
	t := c.Theme()
	// The answer is mirrored so the three pills share one truth: the one that
	// becomes chosen lights up and the one it replaced dims, on the frame the
	// click lands, with no pass asked to rebuild the row.
	answer := ptrState(response)
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Prompt).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.NoShrink(true))
		for _, item := range []struct {
			value       RSVPResponse
			name, glyph string
			ink         s.Color
		}{{Yes, o.Yes, "check", s.Palette.Success}, {Maybe, o.Maybe, "circle-help", s.Palette.Warning}, {No, o.No, "x", s.Palette.Danger}} {
			on := func() bool { return answer.Get() == item.value }
			// The mark is drawn whichever way the branch goes; the swap is there so
			// its arrival replays when the answer moves to or away from this pill,
			// which is what the old remount key did.
			mark := func() { kit.Arrive(glyph(item.glyph, 14), s.Transform{Scale: 0.5}, 0) }
			b := pill(item.name, on, item.ink, func() {
				ui.Show(on, mark, mark)
				ui.Text(item.name).Style(s.FontWeight(s.Bold), s.NoShrink(true))
			})
			b.OnClick(func() {
				if answer.Get() != item.value {
					answer.Set(item.value)
					sound.Play(sound.Select)
					kit.Log("RSVP", "selected", "response", item.value)
				}
			})
		}
	})
	return root
}
