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
	Content func()
	// Composer builds the docked input, usually a GlassComposer.
	Composer func()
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
	t := ui.Untrack(c.Theme)
	inset := max(0, o.TopInset)
	root := ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.MinWidth(0), style.Overflow(style.Clip))
	height := l.height
	if height <= 0 {
		height = restingComposer
	}
	s.resume()
	// 起手这一次是装配时读的快照：滚动位置是窗口值，装配体里直接读会被 1.0 记成
	// 「读一次就再也不跟」；往后「还在不在末尾」由下面那颗按钮自己用 Show 跟。
	follow := ui.Untrack(s.AtLatest) && !s.paused
	if follow {
		s.JumpToLatest()
	}
	// 卡片和底栏的高都是量出来的：1.0 的视图不重跑，量到新的高就要一帧重画，
	// 模糊的范围才跟得上卡片。
	measure := func() []float32 {
		return []float32{float32(int(l.cardHeight + 0.5)), float32(int(l.height + 0.5))}
	}
	root.Children(func() {
		layout.ScrollArea(layout.ScrollAreaOptions{
			State: s.scroll(), BarTop: inset, BarBottom: height + 8,
		}, func() {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Align(style.Center), style.Padding(t.Space(5)+inset, t.Space(3), 0, t.Space(3))).Children(func() {
				ui.Column().Key("turns").Style(style.Width(style.Fill), style.MaxWidth(ContentWidth), style.MinWidth(0), style.Gap(t.Space(6))).Children(func() {
					if o.Content != nil {
						o.Content()
					}
				})
				ui.Box().Key("composer-clearance").Style(style.Height(height+t.Space(3)), style.NoShrink(true))
			})
		}).Key("transcript").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
		// 模糊到静止卡片的中间：卡片量出来之后按新高度重装配这一段。
		edge := func() float32 {
			card := l.cardHeight
			if card <= 0 {
				card = restingCard
			}
			return t.Space(2) + l.footerHeight + card/2 - edgeBlurFade
		}
		ui.DynamicOn(func() int { return int(edge()) }, func(int) {
			// Bare blur: the default tint would wash the transcript out.
			layout.ScrollEdge(layout.ScrollEdgeOptions{
				Style: layout.ScrollEdgeBlur, Bottom: true, Extent: edge(), Uncolored: true,
			})
		})
		// 跳到底里那颗按钮常驻，按「还在不在末尾」显隐：1.0 的视图不重跑，
		// 滚动位置一变，Show 自己收放。
		ui.Show(func() bool { return s.paused || !s.AtLatest() }, func() {
			jump(o.JumpLabel, height, s)
		})
		ui.Row().Key("floating-composer").Style(style.Position(style.Absolute), style.Attach(style.AnchorBottom, style.AnchorBottom), style.Width(style.Fill), style.Justify(style.Center), style.Padding(0, t.Space(3), t.Space(2), t.Space(3))).Draw(func(_ *ui.Painter, r ui.Rect) {
			if l.height != r.H {
				l.height = r.H
			}
		}).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(ContentWidth), style.MinWidth(0)).Children(func() {
				if o.Composer != nil {
					o.Composer()
				}
			})
		})
	})
	kit.Settle(root, measure(), measure)
	return root
}

// jump floats over the transcript to resume following its newest turn.
func jump(label string, height float32, s *ConversationState) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).
		Style(style.Padding(0), style.Radius(t.Space(4)), style.Position(style.Absolute), style.Attach(style.AnchorBottom, style.AnchorBottom), style.Bottom(height+t.Space(3))))
	bHot := kit.Hover(b)
	shadow := style.RGBA(0, 0, 0, 0.08)
	if t.Dark {
		shadow = style.RGBA(0, 0, 0, 0.22)
	}
	// A soft lift keeps the control off the transcript without a hard edge.
	b.Style(style.BorderWidth(0), style.BorderColor(style.Transparent)).Style(style.TextColor(style.Palette.Text)).Style(style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: shadow})).
		MaterialFunc(func() ui.Material {
			tint := style.Palette.Background.Alpha(.75)
			if bHot.Get() {
				tint = style.Palette.Background.Alpha(.85)
			}
			return glass.Glass{Style: glass.Regular, Tint: tint, Interactive: true}
		}).
		Children(func() {
			ui.Icon(icon.Must("arrow-down")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
		})
	b.OnClick(func() {
		s.JumpToLatest()
		sound.Play(sound.Tap)
	})
}
