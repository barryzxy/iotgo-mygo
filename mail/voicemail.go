package mail

import (
	"fmt"
	"hash/fnv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoiceMessage is one voicemail and transcript; Length is optional.
type VoiceMessage struct {
	ID, Sender, Time, Transcript string
	Length                       time.Duration
}

// VoicemailOptions word the card and play buttons.
type VoicemailOptions struct{ Title, Play, Pause string }

// Voicemail plays messages and reveals transcripts; cue Toggle.
func Voicemail(messages []VoiceMessage, playing *int, o VoicemailOptions) ui.Element {
	c := ui.Current()
	if len(messages) == 0 || playing == nil || *playing < -1 || *playing >= len(messages) {
		panic("mail: Voicemail needs messages and valid state")
	}
	ids := make([]string, len(messages))
	for i, m := range messages {
		if m.Sender == "" || m.Time == "" || m.Transcript == "" || m.Length < 0 {
			panic(fmt.Sprintf("mail: Voicemail message %q needs sender, time, and transcript", m.ID))
		}
		ids[i] = m.ID
	}
	unique("Voicemail", ids)
	def(&o.Title, "Voicemail")
	def(&o.Play, "Play")
	def(&o.Pause, "Pause")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("voicemail", o.Title, func() { kit.Chip(fmt.Sprint(len(messages)), style.Palette.TextMuted) })
		list := ui.Column().Style(style.Width(style.Fill))
		list.Children(func() {
			for i, m := range messages {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(m.ID)
				on := *playing == i
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				item := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(2.5), t.Space(3)))
				if i < len(messages)-1 {
					// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
					item.BorderWidth(0, 0, 1, 0).BorderColor(style.Palette.Border)
				}
				kit.Stagger(list, item, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
						label, mark := o.Play, "play"
						if on {
							label, mark = o.Pause, "pause"
						}
						b := kit.Press(ui.ButtonBase().Label(label).Size(t.Space(9), t.Space(9)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.TextColor(style.Palette.
							AccentText)).Checked(on))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						b.Background(b.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(b.Hovered())), ui.Snappy))
						b.Children(func() {
							c.Key(mark)
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(glyph(mark, 14), style.Transform{Scale: 0.5}, 0)
						})
						// TODO(mygo 1.0): this handler changes *playing, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						b.OnClick(func() {
							if on {
								*playing = -1
							} else {
								*playing = i
							}
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("Voicemail", "toggled", "index", i, "playing", *playing == i)
						})
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1))).Children(func() {
							// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(m.Sender).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(m.Time).Style(style.FontSize(t.Rem(0.7)), style.NoShrink(true))
							})
							wave(m, on)
						})
						if m.Length > 0 {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(clock(m.Length)).Style(style.FontSize(t.Rem(0.72)), style.NoShrink(true))
						}
					})
					layout.Collapse(on, func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Background(style.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(m.Transcript).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.Padding(t.Space(2), t.Space(2.5)), style.Radius(t.Radius), style.Background(style.Palette.
							SurfaceHover.Alpha(0.6)))
					})
				})
			}
		})
	})
	return root
}

// wave draws a message's bars; playing sweeps them in accent.
func wave(m VoiceMessage, on bool) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	bars := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(6)))
	length := m.Length
	if length <= 0 {
		length = 8 * time.Second
	}
	head := float32(0)
	if on {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		head = bars.Loop("play", length, ui.Linear)
	}
	h := fnv.New64a()
	h.Write([]byte(m.ID))
	seed := h.Sum64()
	bars.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		const n = 32
		w := r.W / n
		s := seed
		for k := range n {
			s = s*6364136223846793005 + 1442695040888963407
			level := 0.25 + 0.75*float32(s>>40)/float32(1<<24)
			bh := r.H * level
			ink := style.Palette.Border
			if on && float32(k)/n < head {
				ink = style.Palette.Accent
			}
			p.Fill(ui.Rect{X: r.X + float32(k)*w + w*0.2, Y: r.Y + (r.H-bh)/2, W: w * 0.6, H: bh}, ink, w*0.3)
		}
	}))
}
