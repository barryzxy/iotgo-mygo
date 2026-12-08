package motion

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToolbarItem is one icon tab in ToolbarExpandable.
type ToolbarItem struct {
	ID, Label, Glyph string
	Icon             *ui.SVG
	Content          func()
}

// ToolbarExpandableOptions tunes the shell and its drawer.
type ToolbarExpandableOptions struct {
	Width, PanelHeight       float32
	Stiffness, Damping, Mass float64
}

// ToolbarExpandable draws an icon bar with an expanding drawer panel.
func ToolbarExpandable(items []ToolbarItem, activeIndex *int, o ToolbarExpandableOptions) ui.Element {
	t := ui.Untrack(ui.Current().Theme)
	if o.Width <= 0 {
		o.Width = 280
	}
	if o.PanelHeight <= 0 {
		o.PanelHeight = 112
	}
	// activeIndex 是宿主的普通指针：建件时播种，之后由点击一并写回。
	from := -1
	if activeIndex != nil {
		from = *activeIndex
	}
	sel := ui.NewSignal(from)
	isOpen := func(active int) bool { return active >= 0 && active < len(items) }

	shell := ui.Column().Style(s.Width(o.Width), s.Radius(float32(t.Radius)), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip))
	if t.Dark {
		shell.Style(s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 10, Spread: -2, Color: s.RGB(0, 0, 0).Alpha(0.40)}))
	} else {
		shell.Style(s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 10, Spread: -2, Color: s.RGB(9, 9, 11).Alpha(0.07)}))
	}

	target := func() float32 {
		if isOpen(sel.Get()) {
			return o.PanelHeight
		}
		return 0
	}
	sp := ui.SpringOptions{Stiffness: orFloat(o.Stiffness, 320), Damping: orFloat(o.Damping, 28), Mass: orFloat(o.Mass, 0.7)}
	var drawerAnim *ui.Animated
	if still() {
		drawerAnim = ui.AnimateTo(target, ui.Snappy)
	} else {
		drawerAnim = ui.Spring(target, sp)
	}
	drawerH := func() float32 { return clamp32(drawerAnim.Get(), 0, o.PanelHeight*1.2) }
	drawerOp := func() float32 { return clamp32(drawerH()/maxF(o.PanelHeight, 1), 0, 1) }

	shell.Children(func() {
		ui.Show(func() bool { return drawerH() > 1 }, func() {
			ui.Box().Key("drawer").Style(s.Width(s.Percent(100)), s.Height(drawerH), s.Overflow(s.Clip), s.BorderColor(s.Palette.Border), s.Opacity(drawerOp), s.BorderWidth(0, 0, 1, 0)).
				Children(func() {
					ui.DynamicOn(sel.Get, func(active int) {
						if !isOpen(active) || items[active].Content == nil {
							return
						}
						ui.Column().Style(s.Width(s.Percent(100)), s.Padding(12, 14), s.Gap(t.Space(1))).
							Children(items[active].Content)
					})
				})
		})
		ui.Row().Key("bar").Style(s.Width(s.Percent(100)), s.Padding(6), s.Justify(s.SpaceAround), s.Align(s.Center)).Children(func() {
			for i, item := range items {
				toolbarBtn(t, i, item, sel, activeIndex)
			}
		})
	})
	return shell
}

func toolbarBtn(t *ui.Theme, idx int, item ToolbarItem, sel *ui.Signal[int], activeIndex *int) {
	name := item.Label
	if name == "" {
		name = item.Glyph
	}
	hover := ui.NewSignal(false)
	btn := ui.Box().Key(idx).Style(s.Width(38), s.Height(34), s.Radius(float32(t.Radius)*0.6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Label(name).Tooltip(item.Label)
	btn.OnHover(func(in bool) { hover.Set(in) })
	btn.OnClick(func() {
		// 选中两头都要动：宿主给了指针就一并写回，没给就自己存着。
		next := idx
		if sel.Peek() == idx {
			next = -1
		}
		sel.Set(next)
		if activeIndex != nil {
			*activeIndex = next
		}
	})
	// 底色与墨色都跟着选中、悬停走：写成绑定，点下去才看得见变化。
	btn.Style(s.Background(func() s.Color {
		switch {
		case sel.Get() == idx:
			return t.SurfaceHover
		case hover.Get():
			return t.SurfacePressed
		}
		return s.Color{}
	}))
	fg := func() s.Color {
		if sel.Get() == idx || hover.Get() {
			return t.Text
		}
		return t.TextMuted
	}
	btn.Children(func() {
		if item.Icon != nil {
			ui.Icon(item.Icon).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(fg))
		} else {
			ui.Text(item.Glyph).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(fg), s.SingleLine(true))
		}
	})
}

func clamp32(v, lo, hi float32) float32 {
	return min(max(v, lo), hi)
}

func orFloat(v, fallback float64) float64 {
	if v == 0 {
		return fallback
	}
	return v
}

func maxF(a, b float32) float32 {
	return max(a, b)
}
