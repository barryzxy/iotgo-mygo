package dashboard

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WidgetGridOptions word the grid; Hint sits under each title.
type WidgetGridOptions struct{ Hint string }

// WidgetGrid lays widgets in two columns, dragged; cue Drop.
func WidgetGrid(titles *[]string, o WidgetGridOptions) ui.Element {
	c := ui.Current()
	if titles == nil || len(*titles) == 0 {
		panic("dashboard: WidgetGrid needs widgets")
	}
	unique("WidgetGrid", *titles)
	def(&o.Hint, "Drag to reorder")
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	// gridID 是这张网格的身份证：拖起方和放下方必须拿到同一个指针，
	// 别处同类型网格的拖拽值才进不来，所以不能用值拷贝。
	gridID := new(int)
	// 视图 1.0 只装配一次：换过次序推一格版本号，格子自己会挪位。
	rev := ui.NewSignal(0)
	// at 现查一个标题的位次：格子被挪过之后，装配时记下的下标就不作数了。
	at := func(title string) int { return slices.Index(*titles, title) }
	root.Children(func() {
		ui.For(func() []string { rev.Get(); return *titles }, func(title string) string { return title }, func(title string) {
			tile := kit.Card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.MinWidth(0), s.Cursor(s.CursorGrab), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true})).Focusable().Label(title).Drag(widgetDrag{id: gridID, title: title}).Key(title)
			tileHot := kit.Hover(tile)

			// 拖到上面的高亮由回调推进信号：1.0 不再每帧回头问控件。
			over := ui.NewSignal(false)
			tile.OnDragOver(func(d widgetDrag, on bool) { over.Set(on && d.id == gridID && d.title != title) })
			tile.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				lift := unit(tileHot.Get()) * 0.5
				return t.Background.Mix(t.Surface, lift).Mix(s.Palette.Accent.Alpha(0.1), unit(over.Get()))
			}, ui.Snappy).Get)).Style(s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(over.Get())) }, ui.Snappy).Get))
			kit.Stagger(root, tile, ui.Untrack(func() int { return at(title) })).Children(func() {
				ink := palette(t, at(title))
				ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(ink.Alpha(0.12)), s.TextColor(ink)).
					Children(func() {
						ui.Icon(icon.Must("layout-dashboard")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
					})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
					ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
					kit.Muted(o.Hint).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.SingleLine(true))
				})
				ui.Icon(icon.Must("grip-vertical")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
			})
			// 放下当场改切片并推一格版本号：1.0 的视图只跑一次，
			// 不能像旧写法那样把结果攒到循环后面统一处理。
			tile.OnDrop(func(d widgetDrag, _ ui.Point) {
				if d.id != gridID || d.title == title {
					return
				}
				from, to := at(d.title), at(title)
				if from < 0 || to < 0 {
					return
				}
				moved := (*titles)[from]
				*titles = slices.Insert(slices.Delete(*titles, from, from+1), to, moved)
				rev.Set(rev.Peek() + 1)
				sound.Play(sound.Drop)
				kit.Log("WidgetGrid", "moved", "from", from, "to", to)
			})
		})
	})
	return root
}

type widgetDrag struct {
	id    *int
	title string
}
