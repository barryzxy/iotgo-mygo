package navigation

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// tabScrollState returns the shared or internal state.
func tabScrollState(s *tabsState, cfg tabsConfig) *ui.ScrollState {
	if cfg.scroll != nil {
		return cfg.scroll
	}
	return &s.scroll
}

// tabBarBand is the width a kept scrollbar needs.
func tabBarBand() float32 {
	c := ui.Current()
	t := c.Theme()
	if track := t.ScrollbarStyle.TrackWidth; track > 0 {
		return track
	}
	thumb := t.ScrollbarStyle.ThumbWidth
	if thumb <= 0 {
		thumb = t.ScrollbarWidth
	}
	if thumb <= 0 {
		thumb = 6
	}
	return thumb + 6
}

// tabViewport keeps fixed slots outside the scroll.
func tabViewport(s *tabsState, cfg tabsConfig) ui.Element {
	var view ui.Element
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if cfg.flow != flowScroll {
		view = ui.Row().Key("viewport").Style(style.Overflow(style.Clip))
		if cfg.axis.vertical() {
			view.Style(style.Direction(style.Vertical))
		}
	} else if cfg.axis.vertical() {
		view = ui.ScrollView().Key("viewport")
	} else {
		view = ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX)).Key("viewport")
	}
	view.Style(style.MinWidth(0)).Style(style.MinHeight(0)).Style(style.Align(style.Stretch))
	// MyGo 把轨道固定在盒子下沿，滚动条会压住页签末端。
	if cfg.flow == flowScroll && cfg.keepBars {
		band := tabBarBand()
		if cfg.axis.vertical() {
			view.Style(style.Padding(0, band, 0, 0))
		} else {
			view.Style(style.Padding(0, 0, band, 0))
		}
	}
	if !cfg.compactAdd() {
		view.Style(style.Grow(1))
	}
	if cfg.axis.vertical() {
		view.Style(style.AlignSelf(style.Stretch))
	}
	if cfg.flow == flowScroll {
		track := tabScrollState(s, cfg)
		view.TrackScroll(track)
		if cfg.keepBars {
			view.KeepScrollbars(true)
		} else {
			// 溢出已由菜单、滚轮、键盘和自动定位兜底，故默认只撤条不撤滚动。
			view.Scrollbars(false)
		}
		if !cfg.axis.vertical() {
			view.HandleInput(func(ev ui.InputEvent) bool {
				// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
				if ev.Kind != ui.InputScroll || ev.DX != 0 || ev.DY == 0 || track.MaxX <= 0 {
					return false
				}
				track.ScrollTo(track.X+ev.DY, 0, ui.Smooth)
				return true
			})
		}
	}
	return view
}

// tabContentBounds counts overflowing custom sizes.
func tabContentBounds(list ui.Element, tabs []ui.Element) ui.Rect {
	r := list.LayoutBounds()
	for _, tab := range tabs {
		b := tab.LayoutBounds()
		r.W = max(r.W, b.X+b.W-r.X)
		r.H = max(r.H, b.Y+b.H-r.Y)
	}
	return r
}

// tabReserveOverflow lets scroll see the Flex overflow.
func tabReserveOverflow(list ui.Element, tabs []ui.Element, cfg tabsConfig) {
	if cfg.flow != flowScroll || (cfg.just != justifyFill && cfg.tabLayout == nil) {
		return
	}
	bounds, content := list.LayoutBounds(), tabContentBounds(list, tabs)
	space := ui.Box().Key("overflow-extent").Style(style.NoShrink(true))
	if cfg.axis.vertical() {
		space.Style(style.Width(0), style.Height(max(0, content.H-bounds.H)))
	} else {
		space.Style(style.Width(max(0, content.W-bounds.W)), style.Height(0))
	}
}

// tabOverflowing checks the current main axis.
func tabOverflowing(s *tabsState, cfg tabsConfig) bool {
	track := tabScrollState(s, cfg)
	if cfg.axis.vertical() {
		return track.MaxY > .5
	}
	return track.MaxX > .5
}

// tabSizeChanged ignores rounding in scroll coords.
func tabSizeChanged(a, b ui.Rect) bool {
	return math.Abs(float64(a.W-b.W)) > .01 || math.Abs(float64(a.H-b.H)) > .01
}

// tabRevealOffset lands near ScrollIntoView's nearest.
func tabRevealOffset(vb, tb ui.Rect, offset float32, vertical bool, limit float32) (float32, bool) {
	if tb.W <= 0 || tb.H <= 0 {
		return offset, false
	}
	start, size, box, room := tb.X, tb.W, vb.X, vb.W
	if vertical {
		start, size, box, room = tb.Y, tb.H, vb.Y, vb.H
	}
	// LayoutBounds lags one round, so keep a half-DIP margin.
	if start >= box-.5 && start+size <= box+room+.5 {
		return offset, false
	}
	content := start + offset
	want := content - box
	if size <= room && content+size > box+room {
		want = content + size - box - room
	}
	want = max(0, want)
	if limit > 0 {
		want = min(want, limit)
	}
	return want, want != offset
}

// tabUpdateViewport reveals only when it may help.
func tabUpdateViewport(s *tabsState, view, list ui.Element, tabs []ui.Element, selected int, cfg tabsConfig) {
	c := ui.Current()
	lr := tabContentBounds(list, tabs)
	track := tabScrollState(s, cfg)
	// 滚入理由：换页、内容增删变宽、窗口缩放；视口随按钮显隐不算。
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width, height := c.Size()
	changed := !s.warm || s.lastSelected != selected || s.lastCount != len(tabs) ||
		tabSizeChanged(s.lastContent, lr) || s.lastAxis != cfg.axis ||
		math.Abs(float64(s.lastWidth-width)) > .01 || math.Abs(float64(s.lastHeight-height)) > .01
	if changed {
		if selected >= 0 && cfg.flow == flowScroll {
			vb, tb := view.LayoutBounds(), tabs[selected].LayoutBounds()
			offset, limit := track.X, track.MaxX
			if cfg.axis.vertical() {
				offset, limit = track.Y, track.MaxY
			}
			if want, moved := tabRevealOffset(vb, tb, offset, cfg.axis.vertical(), limit); moved {
				// 写偏移而非 ScrollIntoView：后者会停掉翻页按钮的 ScrollTo 滑行。
				if cfg.axis.vertical() {
					track.Y = want
				} else {
					track.X = want
				}
			}
		}
		// First layout changes get a follow-up frame.
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	}
	s.warm, s.lastSelected, s.lastCount = true, selected, len(tabs)
	s.lastContent, s.lastAxis = lr, cfg.axis
	s.lastWidth, s.lastHeight = width, height
	if cfg.flow != flowScroll {
		return
	}
	offset, limit := track.X, track.MaxX
	if cfg.axis.vertical() {
		offset, limit = track.Y, track.MaxY
	}
	start, end := offset > .5, offset < limit-.5
	vertical, color, fade := cfg.axis.vertical(), style.Palette.Background, c.Theme().Space(3)
	view.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if start {
			box := r
			angle := float32(90)
			if vertical {
				box.H, angle = min(fade, r.H/2), 180
			} else {
				box.W = min(fade, r.W/2)
			}
			p.FillGradient(box, ui.LinearGradient{From: color, To: color.Alpha(0), Angle: angle}, 0)
		}
		if end {
			box := r
			angle := float32(90)
			if vertical {
				box.H, angle = min(fade, r.H/2), 180
				box.Y += r.H - box.H
			} else {
				box.W = min(fade, r.W/2)
				box.X += r.W - box.W
			}
			p.FillGradient(box, ui.LinearGradient{From: color.Alpha(0), To: color, Angle: angle}, 0)
		}
	})
}
