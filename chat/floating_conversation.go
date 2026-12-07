package chat

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContentWidth is the reading width of transcripts and composers.
const ContentWidth = 720

// FloatingConversationOptions supplies a FloatingConversation's views.
type FloatingConversationOptions struct {
	// JumpLabel names the button that resumes following. Required.
	JumpLabel string
	// Content builds the turns, usually with Turn.
	Content func(*ui.Context)
	// Composer builds the docked input, usually a GlassComposer.
	Composer func(*ui.Context)
	// TopInset clears a header the transcript scrolls under; negative is zero.
	TopInset float32
}

// FloatingConversation scrolls the transcript behind a floating composer, but
// leaves enough trailing space to keep the newest turn clear. The blur runs
// from the bottom edge to the middle of the resting card, not after the card
// as it grows. Bound the parent's height and localize JumpLabel; builders run
// synchronously, and the application owns both states.
func FloatingConversation(l *FloatingConversationState, s *ConversationState, o FloatingConversationOptions) ui.Element {
	c := ui.Current()
	if l == nil || s == nil {
		panic("chat: FloatingConversation needs a layout and a state")
	}
	if o.JumpLabel == "" {
		panic("chat: FloatingConversation needs a jump label")
	}
	t := c.Theme()
	inset := max(0, o.TopInset)
	root := ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.MinWidth(0), style.Overflow(style.Clip))
	height := l.height
	if height <= 0 {
		height = restingComposer
	}
	s.resume()
	follow := s.AtLatest() && !s.paused
	if follow {
		s.JumpToLatest()
	}
	root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		layout.ScrollArea(c.Key("transcript"), layout.ScrollAreaOptions{
			State: &s.Scroll, BarTop: inset, BarBottom: height + 8,
		}, func() {
			// TODO(mygo 1.0): .Padding(t.Space(5) + inset) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Align(style.Center), style.Padding(t.Space(5)+inset, t.Space(3), 0, t.Space(3))).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Key("turns").Style(style.Width(style.Fill), style.MaxWidth(ContentWidth), style.MinWidth(0), style.Gap(t.Space(6))).Children(func() {
					if o.Content != nil {
						o.Content()
					}
				})
				// TODO(mygo 1.0): .Height(height + t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Key("composer-clearance").Style(style.Height(height+t.Space(3)), style.NoShrink(true))
			})
		}).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
		card := l.cardHeight
		if card <= 0 {
			card = restingCard
		}
		edge := t.Space(2) + l.footerHeight + card/2 - edgeBlurFade
		// Bare blur: the default tint would wash the transcript out.
		layout.ScrollEdge(layout.ScrollEdgeOptions{
			Style: layout.ScrollEdgeBlur, Bottom: true, Extent: edge, Uncolored: true,
		})
		if !follow {
			jump(o.JumpLabel, height, s)
		}
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Key("floating-composer").Style(style.Position(style.Absolute), style.Attach(style.AnchorBottom, style.AnchorBottom), style.Width(style.Fill), style.Justify(style.Center), style.Padding(0, t.Space(3), t.Space(2), t.Space(3))).Draw(func(_ *ui.Painter, r ui.Rect) {
			if l.height != r.H {
				l.height = r.H
				// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
				c.Invalidate()
			}
		}).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(ContentWidth), style.MinWidth(0)).Children(func() {
				if o.Composer != nil {
					o.Composer()
				}
			})
		})
	})
	return root
}

// jump floats over the transcript to resume following its newest turn.
func jump(label string, height float32, s *ConversationState) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Radius(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Bottom(height + t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Bottom(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).
		Style(style.Padding(0), style.Radius(t.Space(4)), style.Position(style.Absolute), style.Attach(style.AnchorBottom, style.AnchorBottom), style.Bottom(height+t.Space(3))))
	tint := style.Palette.Background.Alpha(.75)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		tint = style.Palette.Background.Alpha(.85)
	}
	shadow := style.RGBA(0, 0, 0, 0.08)
	if t.Dark {
		shadow = style.RGBA(0, 0, 0, 0.22)
	}
	// A soft lift keeps the control off the transcript without a hard edge.
	// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	b.Style(style.BorderWidth(0), style.BorderColor(style.Transparent)).Style(style.TextColor(style.Palette.Text)).Style(style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: shadow})).
		Material(glass.Glass{Style: glass.Regular, Tint: tint, Interactive: true}).
		Children(func() {
			ui.Icon(icon.Must("arrow-down")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
		})
	b.OnClick(func() {
		s.JumpToLatest()
		sound.Play(sound.Tap)
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	})
}
