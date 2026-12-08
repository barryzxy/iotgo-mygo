package motion

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToolbarDynamicOptions tunes the pill and its search bar.
type ToolbarDynamicOptions struct {
	Placeholder   string
	CompactWidth  float32
	ExpandedWidth float32
	Open          *bool
	UserIcon      *ui.SVG
	SearchIcon    *ui.SVG
	BackIcon      *ui.SVG
	Stiffness     float64
	Damping       float64
	Mass          float64
}

// ToolbarDynamic is a compact pill that springs wider into a live search bar.
func ToolbarDynamic(query *string, o ToolbarDynamicOptions) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	if o.Placeholder == "" {
		o.Placeholder = "Search"
	}
	if o.CompactWidth <= 0 {
		o.CompactWidth = 94
	}
	if o.ExpandedWidth <= 0 {
		o.ExpandedWidth = 272
	}
	pill := ui.Box().Style(s.Radius(float32(t.Radius)), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip))
	if t.Dark {
		pill.Style(s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 10, Spread: -2, Color: s.RGB(0, 0, 0).Alpha(0.40)}))
	} else {
		pill.Style(s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 10, Spread: -2, Color: s.RGB(9, 9, 11).Alpha(0.07)}))
	}

	// Open 是普通指针，只在挂载那刻播种：之后谁改它谁走 setOpen，两边一并写回。
	openLatch := ui.NewSignal(o.Open != nil && *o.Open)
	isOpen := func() bool { return openLatch.Get() }
	setOpen := func(v bool) {
		was := isOpen()
		if v != was {
			if v {
				sound.Play(sound.Open)
			} else {
				sound.Play(sound.Close)
			}
		}
		openLatch.Set(v)
		if o.Open != nil {
			*o.Open = v
		}
	}

	target := func() float32 {
		if isOpen() {
			return o.ExpandedWidth
		}
		return o.CompactWidth
	}
	sp := ui.SpringOptions{Stiffness: orFloat(o.Stiffness, 340), Damping: orFloat(o.Damping, 28), Mass: orFloat(o.Mass, 0.7)}
	var curW *ui.Animated
	if still() {
		curW = ui.AnimateTo(target, ui.Snappy)
	} else {
		curW = ui.Spring(target, sp)
	}
	pill.Style(s.Width(curW.Get), s.Padding(6))

	pill.Children(func() {
		ui.DynamicOn(openLatch.Get, func(open bool) {
			if !open {
				ui.Row().Key("closed").Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					pillIcon(t, "user", o.UserIcon, "U", nil)
					pillIcon(t, "search", o.SearchIcon, "S", func() { setOpen(true) })
				})
				return
			}
			ui.Row().Key("open").Style(s.Width(s.Percent(100)), s.Align(s.Center), s.Gap(6)).Children(func() {
				pillIcon(t, "back", o.BackIcon, "←", func() { setOpen(false) })
				qSig := ui.NewSignal("")
				if query != nil {
					qSig = ptrString(query)
				}
				inp := ui.TextInput(qSig).
					Placeholder(o.Placeholder).Style(s.Grow(1), s.MinWidth(0), s.Height(34), s.Padding(0, 10), s.Radius(float32(t.Radius)*0.6), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.FontSize(12.5), s.TextColor(s.Palette.Text), s.PlaceholderColor(s.Palette.TextMuted))
				inp.OnShortcut(0, ui.KeyEscape, func() { setOpen(false) })
			})
		})
	})
	return pill
}

func pillIcon(t *ui.Theme, key string, icon *ui.SVG, fallback string, onClick func()) {
	hover := ui.NewSignal(false)
	b := ui.Box().Key(key).Style(s.Width(34), s.Height(34), s.NoShrink(true), s.Radius(float32(t.Radius)*0.6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(t.SurfaceHover))).Label(key)
	b.OnHover(func(in bool) { hover.Set(in) })
	b.OnClick(func() {
		if onClick != nil {
			onClick()
		}
	})
	b.Children(func() {
		// 前景色跟着悬停走：写成绑定，指针进来才真会变色。
		fg := func() s.Color {
			if hover.Get() {
				return t.Text
			}
			return t.TextMuted
		}
		if icon != nil {
			ui.Icon(icon).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(fg))
		} else {
			ui.Text(fallback).Style(s.FontSize(14), s.FontWeight(600), s.TextColor(fg), s.SingleLine(true))
		}
	})
}
