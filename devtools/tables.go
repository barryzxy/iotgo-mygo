package devtools

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Table is one database table; Size is in bytes.
type Table struct {
	Name       string
	Rows, Size int64
}

// TablesOptions word the panel; Row and Rows take a count.
type TablesOptions struct{ Title, Empty, Row, Rows string }

// Tables lists database tables with rows and size; cue Select.
func Tables(tables []Table, selected *string, o TablesOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Tables")
	if selected == nil {
		panic(fmt.Sprintf("devtools: Tables %q needs a selection", o.Title))
	}
	names := make([]string, len(tables))
	var largest int64
	for i, tb := range tables {
		if tb.Rows < 0 || tb.Size < 0 {
			panic(fmt.Sprintf("devtools: Tables %q needs non-negative rows and size", tb.Name))
		}
		names[i] = tb.Name
		largest = max(largest, tb.Size)
	}
	if len(tables) > 0 {
		unique("Tables", names)
	}
	def(&o.Empty, "No tables")
	def(&o.Row, "%s row")
	def(&o.Rows, "%s rows")
	t := ui.Untrack(c.Theme)
	// 选中项照宿主指针镜像成信号：高亮与无障碍的 Checked 都读它，点哪行哪行亮，
	// 而不是把 on 定在装配那一轮（同 FlameGraph）。
	sel := ptrString(selected)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("database", o.Title, func() { kit.Chip(fmt.Sprint(len(tables)), s.Palette.Accent) })
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			if len(tables) == 0 {
				empty("database", o.Empty)
			}
			for i, tb := range tables {
				on := func() bool { return sel.Get() == tb.Name }
				b := kit.Press(ui.ButtonBase().Label(tb.Name).Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(tb.Name)
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.08), unit(on()))
				}, ui.Snappy).Get))
				kit.Stagger(list, b, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						// tile 与 meter 收的都是定色，所以各进一座岛：切表时只重画
						// 这两小块墨色，行本身不重播入场。
						ui.Dynamic(func() {
							tile("table-2", rowInk(on()), t.Space(8))
						})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							ui.Text(tb.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							format := o.Rows
							if tb.Rows == 1 {
								format = o.Row
							}
							kit.Muted(fmt.Sprintf(format, number(tb.Rows))).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						})
						ui.Column().Style(s.Width(t.Space(18)), s.NoShrink(true), s.Gap(t.Space(0.75)), s.Align(s.End)).Children(func() {
							typography.Bytes(tb.Size).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
							share := float32(0)
							if largest > 0 {
								share = float32(float64(tb.Size) / float64(largest))
							}
							ui.Dynamic(func() {
								meter(share, rowInk(on())).Style(s.Height(t.Space(1)))
							})
						})
					})
				})
				b.OnClick(func() {
					if sel.Peek() != tb.Name {
						sel.Set(tb.Name)
						// 只通知宿主它改过值（1.0 的 SetChanged 不重跑子树），
						// 界面这边靠 sel 每帧读数自己跟上。
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Tables", "selected", "index", i)
					}
				})
			}
		})
	})
	return root
}
