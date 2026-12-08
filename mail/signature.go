package mail

import (
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SignatureOptions word the card, the field and the preview.
type SignatureOptions struct{ Title, Placeholder, Preview, Empty string }

// Signature edits a signature with live preview.
func Signature(text *string, o SignatureOptions) ui.Element {
	c := ui.Current()
	if text == nil {
		panic("mail: Signature needs text")
	}
	def(&o.Title, "Email signature")
	def(&o.Placeholder, "Signature")
	def(&o.Preview, "Preview")
	def(&o.Empty, "No signature")
	t := ui.Untrack(c.Theme)
	// The field edits the host's string through a signal, and the preview reads
	// the same one: typing redraws the preview, and a string the app sets from
	// outside reaches both (see ptrString).
	textSig := ptrString(text)
	root := card()
	root.Children(func() {
		kit.CardHead("pen-line", o.Title, nil)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3))).Children(func() {
			field := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			field.Children(func() {
				in := ui.TextAreaBase(textSig).Placeholder(o.Placeholder).Lines(3, 6).Label(o.Placeholder).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill))
				field.Style(s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(in.Focused())) }, ui.Snappy).Get))
				in.OnChange(func() {
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("Signature", "edited", "runes", utf8.RuneCountInString(textSig.Peek()))
				})
			})
			kit.Muted(o.Preview).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
			preview := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
				SurfaceHover.Alpha(0.6)), s.BorderColor(s.Palette.
				Accent.Alpha(0.5)), s.BorderWidth(0, 0, 0, t.Space(0.5)))
			preview.Children(func() {
				// A line per line of the text: the count changes with every
				// edit, so the preview is drawn again rather than bound.
				ui.Dynamic(func() {
					body := strings.TrimSpace(textSig.Get())
					if body == "" {
						kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.8)))
						return
					}
					for i, line := range strings.Split(body, "\n") {
						if line == "" {
							continue
						}
						l := ui.Text(line).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill)).Key(i)
						if i == 0 {
							l.Style(s.FontWeight(s.Bold))
							continue
						}
						l.Style(s.TextColor(s.Palette.TextMuted))
					}
				})
			})
		})
	})
	return root
}
