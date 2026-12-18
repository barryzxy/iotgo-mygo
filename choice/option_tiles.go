package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tile is a labeled Lucide icon tile.
type Tile struct{ Label, Icon string }

// OptionTiles is icon tiles choosing several; checks pop in.
func OptionTiles(label string, tiles []Tile, selected *[]string) ui.Element {
	c := ui.Current()
	labels := make([]string, len(tiles))
	for i, tl := range tiles {
		labels[i] = tl.Label
		icon.Must(tl.Icon)
	}
	distinct("OptionTiles", labels)
	subset("OptionTiles", labels, selected)
	if label == "" {
		panic("choice: OptionTiles needs a label")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(3))).Label(label).FocusGroup(ui.Horizontal)
	return root.Children(func() {
		for _, tl := range tiles {
			tile := tl
			state := ui.NewSignal(slices.Contains(*selected, tile.Label))
			// 回填或原地改切片也要接进选中态；轮询只同步信号，不冒充点按。
			kit.EveryTick(func() { state.Set(slices.Contains(*selected, tile.Label)) })
			b := ui.ToggleBase(state).Label(tile.Label).Style(s.Direction(s.Vertical), s.Gap(t.Space(2)), s.Radius(t.Radius+2)).Style(s.Width(t.Space(24)), s.Height(t.Space(20))).Key(tile.Label)
			bHot := wireHover(b)
			// 三种颜色都跟着选中与悬停变：动画建一次，compute 里读信号，别在 Dynamic 现造。
			fill := ui.AnimateColorTo(func() s.Color {
				if state.Get() {
					return s.Palette.Accent.Alpha(0.06)
				}
				return s.Palette.Background
			}, ui.Snappy)
			edge := ui.AnimateColorTo(func() s.Color {
				switch {
				case state.Get():
					return s.Palette.Accent
				case bHot.Get():
					return t.Border.Mix(t.Text, 0.25)
				}
				return s.Palette.Border
			}, ui.Snappy)
			fg := ui.AnimateColorTo(func() s.Color {
				if state.Get() {
					return s.Palette.Accent
				}
				return s.Palette.Text
			}, quick)
			b.Style(s.Background(fill.Get), s.BorderWidth(1), s.BorderColor(edge.Get), s.TextColor(fg.Get), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
			k := ui.AnimateTo(func() float32 { return unit(state.Get()) }, ui.Bouncy)
			kit.Press(b).Children(func() {
				ui.Icon(icon.Must(tile.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(tile.Label).Style(s.FontSize(t.Rem(0.85)))
				ui.Box().Style(s.Attach(s.AnchorTopRight, s.AnchorTopRight), s.Top(t.Space(1.5)), s.Right(t.Space(1.5)), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Width(t.Space(5)), s.Height(t.Space(5)), s.ScaleX(func() float32 { return max(k.Get(), 0) }), s.ScaleY(func() float32 { return max(k.Get(), 0) }), ui.LiveOpacity(func() float32 { return min(max(k.Get(), 0), 1) })).Children(func() {
					ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				})
			})
			kit.Change(b, sound.Toggle, func() {
				*selected = flip(*selected, tile.Label)
				root.SetChanged()
				kit.Log("OptionTiles", "toggled", "count", len(*selected))
			})
		}
	})
}
