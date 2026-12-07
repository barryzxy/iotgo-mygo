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
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(6), t.Space(5))).Role(ui.RoleGroup)
	move := func(to int) {
		*at = to
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("Testimonials", "moved", "index", to)
	}
	root.Children(func() {
		if o.Title != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Title).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center))
		}
		q := quotes[*at]
		kit.Slide(*at, func() {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(s.Palette.Accent.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				glyph("quote", 28).Style(s.TextColor(s.Palette.Accent.Alpha(0.6)))
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if q.Rating > 0 {
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(0.5)), s.TextColor(s.Palette.Warning)).Children(func() {
						for range q.Rating {
							glyph("star", 14)
						}
					})
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(q.Text).Style(s.FontSize(t.Rem(1)), s.Width(s.Fill), s.TextAlign(s.Center))
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
					avatar(q.Name, q.Photo, 9)
					// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(q.Name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
						if q.Role != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .MaxWidth(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(q.Role).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
						}
					})
				})
			})
		})
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("controls")
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			c.Key("prev")
			prev := arrow(o.Prev, "chevron-left").Disabled(*at == 0)
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if prev.Clicked() && *at > 0 {
				move(*at - 1)
			}
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				for i := range quotes {
					on := i == *at
					// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					d := ui.ButtonBase().Label(fmt.Sprintf(o.Dot, i+1)).Checked(on).Style(s.Height(t.Space(2)), s.Radius(999))
					// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					d.Width(t.Space(2) + t.Space(4)*d.AnimateTo("wide", unit(on), ui.Snappy))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					d.Background(d.AnimateColor("bg", t.Border.Mix(t.TextMuted, unit(d.Hovered())).Mix(t.Accent, unit(on)), ui.Snappy))
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if d.Clicked() && !on {
						move(i)
					}
				}
			})
			c.Key("next")
			next := arrow(o.Next, "chevron-right").Disabled(*at == len(quotes)-1)
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if next.Clicked() && *at < len(quotes)-1 {
				move(*at + 1)
			}
		})
	})
	return root
}
