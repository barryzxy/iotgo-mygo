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
//
// media is read as the composer is made: an image handed to the caller afterwards
// shows only once the composer is made again, which is what the keyed preview slot
// used to approximate by rebuilding the view.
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
	// Everything the composer answers with is a signal made here, once: the draft
	// mirrored into the caller's string, whether media went in, and the three hovers.
	body := ptrString(draft)
	added := ptrBool(mediaAdded)
	xHovered := ui.NewSignal(false)
	addHovered := ui.NewSignal(false)
	sendHovered := ui.NewSignal(false)
	// The meter, the count and the send button all follow the draft, so the length,
	// the share of the limit and the ink are read where they show.
	runes := func() int { return utf8.RuneCountInString(body.Get()) }
	share := func() float32 { return float32(runes()) / float32(o.Limit) }
	ink := func() s.Color {
		switch {
		case runes() > o.Limit:
			return s.Palette.Danger
		case share() >= 0.9:
			return s.Palette.Warning
		}
		return s.Palette.Accent
	}
	has := func() bool { return added.Get() && media != nil }
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background))
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(root.FocusWithin())) }, ui.Snappy).Get))
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.TextAreaBase(body).Placeholder(o.Placeholder).Lines(3, 6).Label(o.Placeholder).Style(s.Width(s.Fill), s.FontSize(t.Rem(0.95)))
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			// Show keeps the preview in its own slot, so putting media in or taking it
			// out does not remake the field and the controls next to it.
			ui.Show(has, func() {
				frame := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover))
				// Arrive installs the enter and the transition, so only the way out is
				// named here: shrinking back to 0.96 is what the old Exit motion did.
				kit.Arrive(frame, s.Transform{Scale: 0.96}, 0).Style(s.Exit(s.Scale(0.96))).Children(func() {
					ui.Image(func() ui.ImageSource { return media }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
					// TODO(mygo 1.0): .Top(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Right(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					x := kit.Press(ui.ButtonBase().Label(o.Remove).Style(s.Position(s.Absolute), s.Top(t.Space(2)), s.Right(t.Space(2)), s.Radius(999), s.TextColor(s.Palette.
						Background)).Style(s.Width(t.Space(7)), s.Height(t.Space(7))))
					x.OnHover(xHovered.Set)
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					x.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.Text.Alpha(0.55).Mix(s.Palette.Text.Alpha(0.75), unit(xHovered.Get()))
					}, ui.Snappy).Get))
					x.Children(func() { glyph("x", 14) })
					x.OnClick(func() {
						added.Set(false)
						sound.Play(sound.Pop)
						kit.Log("PostComposer", "media", "added", false)
					})
				})
			})
		}).Key("preview")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.BorderColor(s.Palette.Border), s.Padding(t.Space(2.5), 0, 0, 0), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			add := kit.Press(ui.ButtonBase().Label(o.Media).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Radius(999), s.TextColor(s.Palette.Accent)).
				Disabled(func() bool { return media == nil || added.Get() })).Key("media")
			add.OnHover(addHovered.Set)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			add.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Accent.Alpha(0.12), unit(addHovered.Get())) }, ui.Snappy).Get))
			add.Children(func() { glyph("image-plus", 18) })
			add.OnClick(func() {
				added.Set(true)
				sound.Play(sound.Pop)
				kit.Log("PostComposer", "media", "added", true)
			})
			ui.Box().Style(s.Grow(1))
			meter := ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.NoShrink(true)).Key("count")
			fill := ui.AnimateTo(func() float32 { return min(share(), 1) }, ui.Smooth)
			stroke := ui.AnimateColorTo(ink, ui.Snappy)
			// Draw follows nothing, so both values the meter watches are watched here.
			ui.Watch(fill.Get, func(_, _ float32) { meter.Repaint() })
			ui.Watch(stroke.Get, func(_, _ s.Color) { meter.Repaint() })
			meter.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(0.5)
				p.StrokePath(ring(cx, cy, rad), t.Space(0.5), s.Palette.Border)
				if v := fill.Get(); v > 0 {
					p.StrokePath(ring(cx, cy, rad).Trim(0, v), t.Space(0.5), stroke.Get())
				}
			}))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			number := kit.Numeric(func() string { return fmt.Sprintf(o.Count, runes(), o.Limit) }).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			number.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(ink(), unit(ink() != s.Palette.Accent)) }, ui.Snappy).Get))
			send = kit.Press(ui.ButtonBase().Label(o.Send).Style(s.Padding(t.Space(1.5), t.Space(4)), s.Radius(999), s.NoShrink(true), s.TextColor(s.Palette.AccentText)).
				Disabled(func() bool { return strings.TrimSpace(body.Get()) == "" || runes() > o.Limit })).Key("send")
			send.OnHover(sendHovered.Set)
			send.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(sendHovered.Get())) }, ui.Snappy).Get))
			send.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Send).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		}).Key("controls")
	})
	send.OnClick(func() {
		sound.Play(sound.Send)
		kit.Log("PostComposer", "sent", "runes", utf8.RuneCountInString(*draft))
	})
	return root, send
}
