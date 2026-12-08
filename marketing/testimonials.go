package marketing

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Quote is one testimonial; zero Rating hides the stars.
type Quote struct {
	Text, Name, Role string
	Photo            *ui.Bitmap
	Rating           int
}

// TestimonialsOptions word the carousel; Dot takes the quote number.
type TestimonialsOptions struct{ Title, Prev, Next, Dot string }

// Testimonials pages through quotes; cue Swipe.
func Testimonials(quotes []Quote, at *int, o TestimonialsOptions) ui.Element {
	c := ui.Current()
	def(&o.Prev, "Previous quote")
	def(&o.Next, "Next quote")
	def(&o.Dot, "Quote %d")
	if len(quotes) == 0 || at == nil || *at < 0 || *at >= len(quotes) {
		panic(fmt.Sprintf("marketing: Testimonials %q needs quotes and a position among them", o.Title))
	}
	for _, q := range quotes {
		if strings.TrimSpace(q.Text) == "" || strings.TrimSpace(q.Name) == "" || q.Rating < 0 || q.Rating > 5 {
			panic(fmt.Sprintf("marketing: Testimonials quote by %q needs text, a name and a rating of 0 to 5", q.Name))
		}
	}
	t := c.Theme()
	// The position is a signal: the page and the arrows bind to it, and the
	// view itself is assembled only once.
	pos := ptrInt(at)
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(6), t.Space(5))).Role(ui.RoleGroup)
	move := func(to int) {
		pos.Set(to)
		sound.Play(sound.Swipe)
		kit.Log("Testimonials", "moved", "index", to)
	}
	root.Children(func() {
		if o.Title != "" {
			ui.Text(o.Title).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center))
		}
		kit.Slide(pos.Get, func() {
			q := quotes[pos.Peek()]
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
				glyph("quote", 28).Style(s.TextColor(s.Palette.Accent.Alpha(0.6)))
				if q.Rating > 0 {
					ui.Row().Style(s.Gap(t.Space(0.5)), s.TextColor(s.Palette.Warning)).Children(func() {
						for range q.Rating {
							glyph("star", 14)
						}
					})
				}
				ui.Text(q.Text).Style(s.FontSize(t.Rem(1)), s.Width(s.Fill), s.TextAlign(s.Center))
				ui.Row().Style(s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
					avatar(q.Name, q.Photo, 9)
					ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						ui.Text(q.Name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
						if q.Role != "" {
							kit.Muted(q.Role).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
						}
					})
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			prev := arrow(o.Prev, "chevron-left").Disabled(func() bool { return pos.Get() == 0 }).Key("prev")
			prev.OnClick(func() {
				if p := pos.Peek(); p > 0 {
					move(p - 1)
				}
			})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				for i := range quotes {
					on := func() bool { return pos.Get() == i }
					d := ui.ButtonBase().Label(fmt.Sprintf(o.Dot, i+1)).Checked(on).Style(s.Height(t.Space(2)), s.Radius(999))
					dHot := kit.Hover(
						d)

					// The active dot stretches wider, animated from on.
					wide := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
					d.Style(s.Width(func() float32 { return t.Space(2) + t.Space(4)*wide.Get() }))
					d.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Border.Mix(t.TextMuted, unit(dHot.Get())).Mix(t.Accent, unit(on()))
					}, ui.Snappy).Get))
					d.OnClick(func() {
						if !on() {
							move(i)
						}
					})
				}
			})
			next := arrow(o.Next, "chevron-right").Disabled(func() bool { return pos.Get() == len(quotes)-1 }).Key("next")
			next.OnClick(func() {
				if p := pos.Peek(); p < len(quotes)-1 {
					move(p + 1)
				}
			})
		}).Key("controls")
	})
	return root
}
