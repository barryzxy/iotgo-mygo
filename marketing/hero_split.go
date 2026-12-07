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
		// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(6)), s.Align(s.Center), s.Padding(t.Space(6))).Children(func() {
			// TODO(mygo 1.0): .Basis(t.Space(48)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			col := ui.Column().Style(s.Grow(1), s.Basis(t.Space(48)), s.MinWidth(0), s.Gap(t.Space(3)))
			w := col.LayoutBounds().W
			kit.Settle(col, []float32{w}, func() []float32 { return []float32{col.LayoutBounds().W} })
			room := t.Space(60)
			if w > 0 {
				room = max(t.Space(10), min(room, w-2*t.Space(4)-16-t.Space(1.5)))
			}
			col.Children(func() {
				if o.Eyebrow != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(ui.Text(o.Eyebrow).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)),
						s.Transform{Y: t.Space(2)}, 0)
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(ui.Text(title).Style(s.FontSize(t.Rem(1.5)), s.FontWeight(s.Bold), s.Width(s.Fill)), s.Transform{Y: t.Space(3)}, 60*time.Millisecond)
				if text != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(text).Style(s.FontSize(t.Rem(0.88)), s.Width(s.Fill), s.Wrap(true))
				}
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				list.Children(func() {
					for i, p := range o.Points {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						r := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
						kit.Stagger(list, r, i).Children(func() {
							// TODO(mygo 1.0): .Background(s.Palette.Success.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Size(t.Space(5), t.Space(5)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Success.Alpha(0.14)), s.TextColor(s.Palette.
								Success)).Children(func() { glyph("check", 12) })
							// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(p).Style(s.FontSize(t.Rem(0.82)), s.Grow(1), s.MinWidth(0))
						})
					}
				})
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("act")
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Padding(t.Space(1), 0, 0, 0)).Children(func() { button = action(act, "arrow-right", true, room) })
			})
			// TODO(mygo 1.0): .Basis(t.Space(48)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			frame := ui.Box().Style(s.Grow(1), s.Basis(t.Space(48)), s.MinWidth(0), s.AspectRatio(4.0/3), s.Radius(t.Radius*1.5), s.Overflow(s.Clip), s.Background(s.Palette.
				SurfaceHover))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(frame, s.Transform{X: t.Space(4), Scale: 0.96}, 120*time.Millisecond).Children(func() {
				ui.Image(media).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
	})
	if button.Clicked() {
		sound.Play(sound.Tap)
		kit.Log("HeroSplit", "action")
	}
	return root, button
}
