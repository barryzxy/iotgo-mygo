package mail

import (
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MailQuery is one mail search.
type MailQuery struct {
	Text, From         string
	Attachments, Links bool
}

// MailSearchOptions are the search labels.
type MailSearchOptions struct{ Search, From, Attachments, Links string }

// MailSearch edits text, sender, and filter chips.
func MailSearch(query *MailQuery, o MailSearchOptions) ui.Element {
	c := ui.Current()
	if query == nil {
		panic("mail: MailSearch needs a query")
	}
	def(&o.Search, "Search mail")
	def(&o.From, "From")
	def(&o.Attachments, "Has attachment")
	def(&o.Links, "Has link")
	t := ui.Untrack(c.Theme)
	// The fields and chips edit the host's query through signals: the inputs
	// bind them, a chip sets its own, and the host's writes are followed each
	// frame (see ptrString).
	textSig, fromSig := ptrString(&query.Text), ptrString(&query.From)
	root := card().Style(s.Gap(t.Space(2)), s.Padding(t.Space(2.5)))
	root.Children(func() {
		field := func(mark, label string, text *ui.Signal[string]) {
			box := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			box.Children(func() {
				glyph(mark, 14).Style(s.TextColor(s.Palette.TextMuted))
				in := ui.TextInputBase(text).Placeholder(label).Label(label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
				// Focus is a binding of the input, so the ring follows it.
				box.Style(s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(in.Focused())) }, ui.Snappy).Get))
				in.OnChange(func() {
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("MailSearch", "edited", "runes", utf8.RuneCountInString(textSig.Peek())+utf8.RuneCountInString(fromSig.Peek()))
				})
			})
		}
		field("search", o.Search, textSig)
		field("user", o.From, fromSig)
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Children(func() {
			filters := []struct {
				label, mark string
				value       *ui.Signal[bool]
			}{{o.Attachments, "paperclip", ptrBool(&query.Attachments)}, {o.Links, "link", ptrBool(&query.Links)}}
			for i, filter := range filters {
				on := func() bool { return filter.value.Get() }
				chip := kit.Press(ui.ButtonBase().Label(filter.label).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999), s.NoShrink(true)).Checked(on)).Key(i)
				chipHot := kit.Hover(chip)

				chip.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(chipHot.Get())).Mix(s.Palette.Accent.Alpha(0.12), unit(on()))
				}, ui.Snappy).Get))
				chip.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
				chip.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
				chip.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						// The mark swaps with the state, so it is drawn again as
						// the chip turns on rather than bound.
						ui.Dynamic(func() {
							mark := filter.mark
							if on() {
								mark = "check"
							}
							kit.Arrive(glyph(mark, 12), s.Transform{Scale: 0.5}, 0).Key(mark)
						})
						ui.Text(filter.label).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true))
					})
				})
				kit.Click(chip, sound.Toggle, func() {
					filter.value.Set(!filter.value.Peek())
					root.SetChanged()
					kit.Log("MailSearch", "filter", "index", i, "on", filter.value.Peek())
				})
			}
		})
	})
	return root
}
