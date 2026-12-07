package social

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PostComposerOptions tune the composer labels and limit.
type PostComposerOptions struct {
	Placeholder, Media, Remove, Send, Count string
	Limit                                   int
}

// PostComposer edits text with count and media; cue Send.
func PostComposer(draft *string, media ui.ImageSource, mediaAdded *bool, o PostComposerOptions) (root, send ui.Element) {
	c := ui.Current()
	if draft == nil || mediaAdded == nil || o.Limit < 0 {
		panic("social: PostComposer needs draft, media state, and limit")
	}
	def(&o.Placeholder, "What's happening?")
	def(&o.Media, "Add media")
	def(&o.Remove, "Remove media")
	def(&o.Send, "Post")
	def(&o.Count, "%d/%d")
	if o.Limit == 0 {
		o.Limit = 280
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background))
	root.Border(1, root.AnimateColor("ring", t.Border.Mix(t.Accent, unit(root.FocusWithin())), ui.Snappy))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextAreaBase(draft).Placeholder(o.Placeholder).Lines(3, 6).Label(o.Placeholder).Style(s.Width(s.Fill), s.FontSize(t.Rem(0.95)))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if in.Changed() {
			root.SetChanged()
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("preview")
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			if !*mediaAdded || media == nil {
				return
			}
			frame := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover))
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			frame.Transition(ui.ElementTransition{Exit: &ui.Motion{Scale: 0.96}})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(frame, s.Transform{Scale: 0.96}, 0).Children(func() {
				ui.Image(media).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				// TODO(mygo 1.0): .Top(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Right(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				x := kit.Press(ui.ButtonBase().Label(o.Remove).Style(s.Position(s.Absolute), s.Top(t.Space(2)), s.Right(t.Space(2)), s.Radius(999), s.TextColor(s.Palette.
					Background)).Size(t.Space(7), t.Space(7)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				x.Background(x.AnimateColor("bg", s.Palette.Text.Alpha(0.55).Mix(s.Palette.Text.Alpha(0.75), unit(x.Hovered())), ui.Snappy))
				x.Children(func() { glyph("x", 14) })
				// TODO(mygo 1.0): this handler changes *mediaAdded, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				x.OnClick(func() {
					*mediaAdded = false
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("PostComposer", "media", "added", false)
				})
			})
		})
		count := utf8.RuneCountInString(*draft)
		share := float32(count) / float32(o.Limit)
		ink := s.Palette.Accent
		switch {
		case count > o.Limit:
			ink = s.Palette.Danger
		case share >= 0.9:
			ink = s.Palette.Warning
		}
		c.Key("controls")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.BorderColor(s.Palette.Border), s.Padding(t.Space(2.5), 0, 0, 0), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			c.Key("media")
			add := kit.Press(ui.ButtonBase().Label(o.Media).Size(t.Space(8), t.Space(8)).Style(s.Radius(999), s.TextColor(s.Palette.Accent)).Disabled(media == nil || *mediaAdded))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			add.Background(add.AnimateColor("bg", t.Background.Mix(s.Palette.Accent.Alpha(0.12), unit(add.Hovered())), ui.Snappy))
			add.Children(func() { glyph("image-plus", 18) })
			add.OnClick(func() {
				*mediaAdded = true
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("PostComposer", "media", "added", true)
			})
			ui.Box().Style(s.Grow(1))
			c.Key("count")
			meter := ui.Box().Size(t.Space(5), t.Space(5)).Style(s.NoShrink(true))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			fill := meter.AnimateTo("fill", min(share, 1), ui.Smooth)
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			stroke := meter.AnimateColor("ink", ink, ui.Snappy)
			meter.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(0.5)
				p.StrokePath(ring(cx, cy, rad), t.Space(0.5), s.Palette.Border)
				if fill > 0 {
					p.StrokePath(ring(cx, cy, rad).Trim(0, fill), t.Space(0.5), stroke)
				}
			}))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			number := kit.Numeric(fmt.Sprintf(o.Count, count, o.Limit)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			number.TextColor(number.AnimateColor("ink", t.TextMuted.Mix(ink, unit(ink != s.Palette.Accent)), ui.Snappy))
			valid := strings.TrimSpace(*draft) != "" && count <= o.Limit
			c.Key("send")
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			send = kit.Press(ui.ButtonBase().Label(o.Send).Style(s.Padding(t.Space(1.5), t.Space(4)), s.Radius(999), s.NoShrink(true), s.TextColor(s.Palette.AccentText)).Disabled(!valid))
			send.Background(send.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(send.Hovered())), ui.Snappy))
			send.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Send).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
	})
	if send.Clicked() {
		send.SetChanged()
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("PostComposer", "sent", "runes", utf8.RuneCountInString(*draft))
	}
	return root, send
}
