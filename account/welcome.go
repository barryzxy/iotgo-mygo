package account

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Slide is one welcome page.
type Slide struct {
	Icon, Title, Text string
}

// WelcomeOptions word the buttons and the finished state.
type WelcomeOptions struct{ Next, Start, Skip, Done, DoneNote string }

// Welcome steps through slides, then shows done; cue Tap.
func Welcome(slides []Slide, page *int, o WelcomeOptions) ui.Element {
	c := ui.Current()
	if len(slides) == 0 || page == nil || *page < 0 || *page > len(slides) {
		panic("account: Welcome needs slides and a page within them")
	}
	for i, s := range slides {
		if s.Icon == "" || s.Title == "" || s.Text == "" {
			panic(fmt.Sprintf("account: Welcome slide %d %q needs an icon, title and text", i, s.Title))
		}
	}
	def(&o.Next, "Next")
	def(&o.Start, "Get started")
	def(&o.Skip, "Skip")
	def(&o.Done, "Welcome aboard")
	def(&o.DoneNote, "Your workspace is ready.")
	t := ui.Untrack(c.Theme)
	root := card().Style(style.Gap(t.Space(4)), style.Padding(t.Space(6), t.Space(5), t.Space(5), t.Space(5)), style.Align(style.Center))
	// 页码由信号持有，指针经 Watch 回写；跳页与前进都只改信号。
	pg := ptrInt(page)
	root.Children(func() {
		ui.DynamicOn(pg.Get, func(p int) {
			mark, title, text, ink := "party-popper", o.Done, o.DoneNote, style.Palette.Success
			if p < len(slides) {
				s := slides[p]
				mark, title, text, ink = s.Icon, s.Title, s.Text, style.Palette.Accent
			}
			face := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Key(p)
			kit.Arrive(face, style.Transform{X: t.Space(6)}, 0).Children(func() {
				halo := ui.Box().Style(style.Width(t.Space(18)), style.Height(t.Space(18))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(ink.Alpha(0.1)), style.TextColor(ink))
				kit.Arrive(halo, style.Transform{Scale: 0.6, Rotate: -10}, 80*time.Millisecond).Children(func() { glyph(mark, 32) })
				ui.Text(title).Style(style.FontSize(t.Rem(1.15)), style.FontWeight(style.Bold), style.TextAlign(style.Center))
				kit.Muted(text).Style(style.FontSize(t.Rem(0.85)), style.Wrap(true), style.TextAlign(style.Center), style.MaxWidth(t.Space(80)))
			})
			ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
				for i := range slides {
					d := ui.Box().Style(style.Height(t.Space(2)), style.Radius(999))
					d.Style(style.Width(ui.AnimateTo(func() float32 { return t.Space(2) + t.Space(4)*unit(i == p) }, ui.Snappy).Get))
					d.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(i <= p)) }, ui.Snappy).Get))
				}
			}).Key("dots")
			if p == len(slides) {
				return
			}
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
				last := p == len(slides)-1
				if !last {
					skip := outline(o.Skip, o.Skip, "", style.Palette.TextMuted)
					skip.OnClick(func() {
						pg.Set(len(slides))
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("Welcome", "skipped")
					})
				}
				label, arrow := o.Next, "arrow-right"
				if last {
					label, arrow = o.Start, "rocket"
				}
				next := primary(label, arrow).Style(style.Grow(1)).Key("next")
				next.OnClick(func() {
					pg.Set(pg.Get() + 1)
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("Welcome", "page", "index", pg.Peek())
				})
			}).Key("actions")
		})
	})
	return root
}
