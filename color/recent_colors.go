package color

import (
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecentColorsOptions tune RecentColors.
type RecentColorsOptions struct {
	// Max caps the swatches shown; 8 when zero.
	Max int
	// Empty shows before any color is chosen.
	Empty string
}

// recentKey tells apart repeated colors by their order.
type recentKey struct {
	col s.Color
	n   int
}

// RecentColors shows colors newest first; the strip slides in as it appears.
func RecentColors(label string, colors []s.Color, value *s.Color, o RecentColorsOptions) ui.Element {
	c := ui.Current()
	if o.Max == 0 {
		o.Max = 8
	}
	if label == "" || value == nil || o.Max < 1 {
		panic("color: RecentColors needs a label, a color and Max >= 1")
	}
	def(&o.Empty, "No recent colors")
	t := ui.Untrack(c.Theme)
	size := t.Space(8)
	shown := colors[:min(len(colors), o.Max)]
	// 一排色块的进出：1.0 用 s.Enter/s.Exit 加 ui.Animate 叠出来，旧的 ElementTransition 没了。
	// 入场挂在整排上而不是每张色块上：s.Enter 要父级上一帧已经布局过，而调用方换列表时
	// 重建的正是这个 Row（DynamicOn 的容器才是老节点），色块的父级是新建的 Row，
	// 它们只落在静止位，滑入的只有整排。
	slide := s.Of(
		s.Enter(s.X(-size)),
		s.Exit(s.Scale(0.6)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
			Pose:      true,
		}),
	)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.MinHeight(size), s.Align(s.Center), slide).Label(label)
	// 选中的颜色住进信号：点一个色块时它会变，环跟着亮。
	chosen := ui.NewSignal(*value)
	return root.Children(func() {
		if len(shown) == 0 {
			kit.Muted(o.Empty).Key("empty").Style(kit.Enter)
			return
		}
		// 重复的颜色按出现次序编号：同一色值出现两次，两张色块也得各有身份。
		type chip struct {
			col s.Color
			key recentKey
		}
		list := make([]chip, len(shown))
		for i, col := range shown {
			list[i] = chip{col, recentKey{col, i - slices.Index(shown, col)}}
		}
		ui.For(list, func(r chip) recentKey { return r.key }, func(r chip) {
			b := kit.Press(ui.ButtonBase().Label(hexOf(r.col)).Tooltip(hexOf(r.col)).
				Style(s.Width(size), s.Height(size), s.Padding(t.Space(0.5)), s.Radius(t.Radius)))
			ring := ui.AnimateColorTo(func() s.Color {
				if chosen.Get() == r.col {
					return s.Palette.Accent
				}
				return s.Palette.Accent.Alpha(0)
			}, ui.Snappy)
			b.Style(s.BorderWidth(2), s.BorderColor(ring.Get)).Children(func() {
				swatch(r.col, size-t.Space(1)-4, size-t.Space(1)-4)
			})
			kit.Click(b, sound.Select, func() {
				chosen.Set(r.col)
				*value = r.col
				root.SetChanged()
				kit.Log("RecentColors", "picked", "color", hexOf(r.col))
			})
		})
	})
}
