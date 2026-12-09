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
	t := ui.Untrack(c.Theme)
	play := ptrInt(playing)
	root := card()
	root.Children(func() {
		kit.CardHead("voicemail", o.Title, func() { kit.Chip(fmt.Sprint(len(messages)), style.Palette.TextMuted) })
		list := ui.Column().Style(style.Width(style.Fill))
		list.Children(func() {
			for i, m := range messages {
				on := func() bool { return play.Get() == i }
				item := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(2.5), t.Space(3))).Key(m.ID)

				if i < len(messages)-1 {
					item.Style(style.BorderWidth(0, 0, 1, 0)).Style(style.BorderColor(style.Palette.Border))
				}
				kit.Stagger(list, item, i).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
						// The accessible name follows the state, so the button
						// reads as Play or Pause without being made again.
						b := kit.Press(ui.ButtonBase().Label(func() string {
							if on() {
								return o.Pause
							}
							return o.Play
						}).Style(style.Width(t.Space(9)), style.Height(t.Space(9))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.TextColor(style.Palette.
							AccentText)).Checked(on))
						bHot := kit.Hover(
							b)

						b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.AccentHover, unit(bHot.Get())) }, ui.Snappy).Get))
						b.Children(func() {
							// Only the glyph decides what to show from the state,
							// so the icon is the one piece made anew on a toggle.
							ui.Dynamic(func() {
								mark := "play"
								if on() {
									mark = "pause"
								}
								kit.Arrive(glyph(mark, 14), style.Transform{Scale: 0.5}, 0).Key(mark)
							})
						})
						b.OnClick(func() {
							next := i
							if on() {
								next = -1
							}
							play.Set(next)
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("Voicemail", "toggled", "index", i, "playing", next == i)
						})
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1))).Children(func() {
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
								ui.Text(m.Sender).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
								kit.Muted(m.Time).Style(style.FontSize(t.Rem(0.7)), style.NoShrink(true))
							})
							wave(m, play, i)
						})
						if m.Length > 0 {
							kit.Muted(clock(m.Length)).Style(style.FontSize(t.Rem(0.72)), style.NoShrink(true))
						}
					})
					// Collapse takes the binding, so the transcript opens and
					// shuts with the state and the row stays where it is.
					layout.Collapse(on, func() {
						ui.Text(m.Transcript).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.Padding(t.Space(2), t.Space(2.5)), style.Radius(t.Radius), style.Background(style.Palette.
							SurfaceHover.Alpha(0.6)))
					})
				})
			}
		})
	})
	return root
}

// wave draws a message's bars; while it plays the sweep runs in accent.
func wave(m VoiceMessage, play *ui.Signal[int], i int) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	bars := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(6)))
	length := m.Length
	if length <= 0 {
		length = 8 * time.Second
	}
	on := func() bool { return play.Get() == i }
	// One sweep per message, kept across toggles: it plays while the message
	// plays and stops where it is, so a paused card asks for no frames.
	frames := []ui.Keyframe{{Value: 0}, {At: max(length, time.Millisecond), Value: 1, Ease: ui.Linear}}
	head := ui.Loop(length, ui.Linear)
	// 起手该不该跑取快照：之后的开停由下面那条 Watch 管。
	if !ui.Untrack(on) {
		head.Stop()
	}
	ui.Watch(on, func(v, _ bool) {
		if v {
			head.Play(frames, ui.KeyframeOptions{Repeat: ui.RepeatForever})
			return
		}
		head.Stop()
	})
	h := fnv.New64a()
	h.Write([]byte(m.ID))
	seed := h.Sum64()
	bars.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		const n = 32
		w := r.W / n
		s := seed
		// Read the two in the draw, untracked: the sweep itself asks for the
		// frames, so the bars follow it without a binding per bar.
		at, playing := head.Peek(), play.Peek() == i
		for k := range n {
			s = s*6364136223846793005 + 1442695040888963407
			level := 0.25 + 0.75*float32(s>>40)/float32(1<<24)
			bh := r.H * level
			ink := style.Palette.Border
			if playing && float32(k)/n < at {
				ink = style.Palette.Accent
			}
			p.Fill(ui.Rect{X: r.X + float32(k)*w + w*0.2, Y: r.Y + (r.H-bh)/2, W: w * 0.6, H: bh}, ink, w*0.3)
		}
	}))
}
