package marketing

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeroSplitOptions word the hero; Points list under the text.
type HeroSplitOptions struct {
	Eyebrow string
	Points  []string
}

// HeroSplit is a hero with media beside; cue Tap.
func HeroSplit(title, text, act string, media *ui.Bitmap, o HeroSplitOptions) (root, button ui.Element) {
	c := ui.Current()
	if strings.TrimSpace(title) == "" || strings.TrimSpace(act) == "" || media == nil {
		panic(fmt.Sprintf("marketing: HeroSplit %q needs a title, an action and media", title))
	}
	unique("HeroSplit", o.Points)
	t := c.Theme()
	root = card().Style(s.Overflow(s.Clip))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(6)), s.Align(s.Center), s.Padding(t.Space(6))).Children(func() {
			col := ui.Column().Style(s.Grow(1), s.Basis(t.Space(48)), s.MinWidth(0), s.Gap(t.Space(3)))
			// The width settles after the first paint; the bound follows it.
			w := ui.NewSignal(col.LayoutBounds().W)
			kit.Settle(col, []float32{w.Peek()}, func() []float32 {
				w.Set(col.LayoutBounds().W)
				return []float32{w.Peek()}
			})
			room := func() float32 {
				if width := w.Get(); width > 0 {
					return max(t.Space(10), min(t.Space(60), width-2*t.Space(4)-16-t.Space(1.5)))
				}
				return t.Space(60)
			}
			col.Children(func() {
				if o.Eyebrow != "" {
					kit.Arrive(ui.Text(o.Eyebrow).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)),
						s.Transform{Y: t.Space(2)}, 0)
				}
				kit.Arrive(ui.Text(title).Style(s.FontSize(t.Rem(1.5)), s.FontWeight(s.Bold), s.Width(s.Fill)), s.Transform{Y: t.Space(3)}, 60*time.Millisecond)
				if text != "" {
					kit.Muted(text).Style(s.FontSize(t.Rem(0.88)), s.Width(s.Fill), s.Wrap(true))
				}
				list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				list.Children(func() {
					for i, p := range o.Points {
						r := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
						kit.Stagger(list, r, i).Children(func() {
							ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Success.Alpha(0.14)), s.TextColor(s.Palette.
								Success)).Children(func() { glyph("check", 12) })
							ui.Text(p).Style(s.FontSize(t.Rem(0.82)), s.Grow(1), s.MinWidth(0))
						})
					}
				})
				ui.Row().Style(s.Padding(t.Space(1), 0, 0, 0)).Children(func() { button = action(act, "arrow-right", true, room) }).Key("act")
			})
			frame := ui.Box().Style(s.Grow(1), s.Basis(t.Space(48)), s.MinWidth(0), s.AspectRatio(4.0/3), s.Radius(t.Radius*1.5), s.Overflow(s.Clip), s.Background(s.Palette.
				SurfaceHover))
			kit.Arrive(frame, s.Transform{X: t.Space(4), Scale: 0.96}, 120*time.Millisecond).Children(func() {
				ui.Image(media).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
	})
	button.OnClick(func() {
		sound.Play(sound.Tap)
		kit.Log("HeroSplit", "action")
	})
	return root, button
}
