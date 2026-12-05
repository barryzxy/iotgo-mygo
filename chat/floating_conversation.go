package chat

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/plugins/glass"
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
func FloatingConversation(c *ui.Context, l *FloatingConversationState, s *ConversationState, o FloatingConversationOptions) ui.Element {
	if l == nil || s == nil {
		panic("chat: FloatingConversation needs a layout and a state")
	}
	if o.JumpLabel == "" {
		panic("chat: FloatingConversation needs a jump label")
	}
	t := c.Theme()
	inset := max(0, o.TopInset)
	root := ui.Column(c).FillWidth().Grow(1).MinHeight(0).MinWidth(0).Clip()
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
		layout.ScrollArea(c.Key("transcript"), layout.ScrollAreaOptions{
			State: &s.Scroll, BarTop: inset, BarBottom: height + 8,
		}, func() {
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).AlignItems(ui.Center).
				Padding(t.Space(5)+inset, t.Space(3), 0, t.Space(3)).Children(func() {
				ui.Column(c.Key("turns")).FillWidth().MaxWidth(ContentWidth).MinWidth(0).Gap(t.Space(6)).Children(func() {
					if o.Content != nil {
						o.Content(c)
					}
				})
				ui.Box(c.Key("composer-clearance")).Height(height + t.Space(3)).Shrink(0)
			})
		}).FillWidth().Grow(1).MinHeight(0)
		card := l.cardHeight
		if card <= 0 {
			card = restingCard
		}
		edge := t.Space(2) + l.footerHeight + card/2 - edgeBlurFade
		// Bare blur: the default tint would wash the transcript out.
		layout.ScrollEdge(c, layout.ScrollEdgeOptions{
			Style: layout.ScrollEdgeBlur, Bottom: true, Extent: edge, Uncolored: true,
		})
		if !follow {
			jump(c, o.JumpLabel, height, s)
		}
		ui.Row(c.Key("floating-composer")).Absolute().Attach(ui.AnchorBottom, ui.AnchorBottom).
			FillWidth().Justify(ui.Center).Padding(0, t.Space(3), t.Space(2), t.Space(3)).Draw(func(_ *ui.Painter, r ui.Rect) {
			if l.height != r.H {
				l.height = r.H
				c.Invalidate()
			}
		}).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(ContentWidth).MinWidth(0).Children(func() {
				if o.Composer != nil {
					o.Composer(c)
				}
			})
		})
	})
	return root
}

// jump floats over the transcript to resume following its newest turn.
func jump(c *ui.Context, label string, height float32, s *ConversationState) {
	t := c.Theme()
	b := kit.Press(ui.ButtonBase(c).Label(label).Tooltip(label).Size(t.Space(8), t.Space(8)).
		Padding(0).Radius(t.Space(4)).Absolute().Attach(ui.AnchorBottom, ui.AnchorBottom).Bottom(height + t.Space(3)))
	tint := t.Background.Alpha(.75)
	if b.Hovered() {
		tint = t.Background.Alpha(.85)
	}
	shadow := ui.RGBA(0, 0, 0, 0.08)
	if t.Dark {
		shadow = ui.RGBA(0, 0, 0, 0.22)
	}
	// A soft lift keeps the control off the transcript without a hard edge.
	b.Border(0, ui.Transparent).TextColor(t.Text).Shadow(0, 1, 2, 0, shadow).
		Material(glass.Glass{Style: glass.Regular, Tint: tint, Interactive: true}).
		Children(func() { ui.Icon(c, icon.Must("arrow-down")).Size(theme.IconSizePx, theme.IconSizePx) })
	if b.Clicked() {
		s.JumpToLatest()
		sound.Play(sound.Tap)
		c.Invalidate()
	}
}
