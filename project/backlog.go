package project

import (
	"fmt"
	"math"
	"slices"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BacklogOptions word the list; Total takes issues and points.
type BacklogOptions struct{ Title, Total string }

// Backlog orders issues by drag; cue Drop.
func Backlog(issues *[]Issue, o BacklogOptions) ui.Element {
	c := ui.Current()
	if issues == nil || len(*issues) == 0 {
		panic("project: Backlog needs issues")
	}
	def(&o.Title, "Backlog")
	keys := make([]string, len(*issues))
	points := 0
	for i, issue := range *issues {
		validIssue("Backlog", issue)
		keys[i] = issue.Key
		if issue.Points > math.MaxInt-points {
			panic(fmt.Sprintf("project: Backlog %q points overflow", o.Title))
		}
		points += issue.Points
	}
	unique("Backlog", keys)
	def(&o.Total, "%d issues · %d pts")
	t := ui.Untrack(c.Theme)
	root := card()
	// gridID 是这张列表的身份证：拖起方和放下方必须拿到同一个指针，
	// 才能把别处同类型组件的拖拽值挡在外面，所以这里不能用值拷贝。
	gridID := new(int)
	// 视图在 1.0 只装配一次：换过次序推一格版本号，行自己会挪位。
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	// at 现查一条 issue 在列表里的位次：行被挪过之后，装配时记下的下标就不作数了。
	at := func(key string) int {
		return slices.IndexFunc(*issues, func(issue Issue) bool { return issue.Key == key })
	}
	root.Children(func() {
		kit.CardHead("list-ordered", o.Title, func() {
			kit.Chip(fmt.Sprintf(o.Total, len(*issues), points), s.Palette.TextMuted)
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1)))
		list.Children(func() {
			ui.For(func() []Issue { rev.Get(); return *issues }, func(issue Issue) string { return issue.Key }, func(issue Issue) {
				kind, kindInk := issueLook(t, issue.Type)
				level, levelInk := priorityLook(t, issue.Priority)
				row := ui.Row().Style(s.Width(s.Fill), s.MinHeight(t.Space(9)), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius), s.Cursor(s.CursorGrab), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true})).Focusable().Label(issue.Title).Drag(backlogDrag{grid: gridID, key: issue.Key})
				rowHot := kit.Hover(row)
				// 悬停高亮只认这一行自己的信号，拖拽状态由回调推过来，
				// 不再每帧回头问控件「现在有没有东西在上面」。
				over := ui.NewSignal(false)
				row.OnDragOver(func(d backlogDrag, on bool) { over.Set(on && d.key != issue.Key) })
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(0.7*unit(rowHot.Get())).Mix(s.Palette.Accent.Alpha(0.12), unit(over.Get()))
				}, ui.Snappy).Get))
				// 行号绑在 rev 上：行挪了位，数字跟着换，而这一行本身不用重做。
				kit.Stagger(list, row, ui.Untrack(func() int { return at(issue.Key) })).Children(func() {
					glyph("grip-vertical", 14).Style(s.TextColor(s.Palette.TextMuted))
					kit.Numeric(func() string {
						rev.Get()
						return fmt.Sprint(at(issue.Key) + 1)
					}).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted), s.Width(t.Space(4)), s.NoShrink(true))
					glyph(kind, 14).Style(s.TextColor(kindInk))
					ui.Text(issue.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					ui.Text(issue.Title).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					glyph(level, 14).Style(s.TextColor(levelInk))
					if issue.Points > 0 {
						kit.Chip(fmt.Sprint(issue.Points), s.Palette.TextMuted)
					}
					if issue.Assignee != "" {
						display.Avatar(issue.Assignee, nil).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.FontSize(t.Rem(0.6))).Tooltip(issue.Assignee)
					}
				})
				// 放下当场改切片并推一格版本号：1.0 的视图只跑一次，
				// 不能像旧写法那样把结果攒到循环后面再统一处理。
				row.OnDrop(func(d backlogDrag, _ ui.Point) {
					if d.grid != gridID || d.key == issue.Key {
						return
					}
					from, to := at(d.key), at(issue.Key)
					if from < 0 || to < 0 {
						return
					}
					moved := (*issues)[from]
					*issues = slices.Insert(slices.Delete(*issues, from, from+1), to, moved)
					bump()
					sound.Play(sound.Drop)
					kit.Log("Backlog", "moved", "from", from, "to", to)
				})
			})
		})
	})
	return root
}

type backlogDrag struct {
	grid *int
	key  string
}
