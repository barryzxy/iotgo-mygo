package project

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Lane is one Kanban column.
type Lane struct {
	Title string
	Cards []Task
}

// BoardOptions are the board labels; New titles added cards.
type BoardOptions struct{ Add, New, Empty string }

// Board adds draggable Kanban cards; cue Drop.
func Board(lanes *[]Lane, o BoardOptions) ui.Element {
	c := ui.Current()
	if lanes == nil || len(*lanes) == 0 {
		panic("project: Board needs lanes")
	}
	var titles, ids []string
	for _, lane := range *lanes {
		titles = append(titles, lane.Title)
		for _, task := range lane.Cards {
			validTask("Board", task)
			ids = append(ids, task.ID)
		}
	}
	unique("Board", titles)
	unique("Board", ids)
	def(&o.Add, "Add card")
	def(&o.New, "New card")
	def(&o.Empty, "Drop cards here")
	t := ui.Untrack(c.Theme)
	heads := []s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Warning, s.Palette.Success}
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Role(ui.RoleGroup)
	// 同 Backlog：gridID 只用来确认拖拽值和这张看板同源。
	gridID := new(int)
	// made 只在点击回调里自增，给新卡片编一个不重复的编号。
	made := 0
	// 视图在 1.0 只装配一次：改完宿主切片推一格版本号，道、计数与卡片才跟着换。
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	// 道按标题说话：松开时宿主可能已经换过顺序，记着下标会落错道。
	laneAt := func(title string) int {
		return slices.IndexFunc(*lanes, func(lane Lane) bool { return lane.Title == title })
	}
	cardsOf := func(title string) []Task {
		rev.Get()
		if i := laneAt(title); i >= 0 {
			return (*lanes)[i].Cards
		}
		return nil
	}
	// 新编号要避开全场已有的 ID：装配时那份 ids 快照里没有后加的那些。
	taken := func(id string) bool {
		return slices.ContainsFunc(*lanes, func(lane Lane) bool {
			return slices.ContainsFunc(lane.Cards, func(task Task) bool { return task.ID == id })
		})
	}
	// drop 把「哪张卡放到哪条道的哪张卡前面」一次做完，再推一格版本号；
	// 1.0 的视图只跑一次，旧的「先记账、循环后统一处理」行不通了。
	drop := func(d boardDrag, title, before string) {
		if d.grid != gridID {
			return
		}
		to := laneAt(title)
		if to < 0 || !moveCard(*lanes, d.id, to, before) {
			return
		}
		bump()
		sound.Play(sound.Drop)
		kit.Log("Board", "moved", "lane", title)
	}
	root.Children(func() {
		ui.For(func() []string {
			rev.Get()
			out := make([]string, len(*lanes))
			for i, lane := range *lanes {
				out[i] = lane.Title
			}
			return out
		}, func(title string) string { return title }, func(title string) {
			i := laneAt(title)
			if i < 0 {
				return
			}
			zone := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Padding(t.Space(2)), s.Radius(t.Radius))
			// 整条道只在「有卡片悬在它上方」时亮一下，状态由回调推进信号。
			over := ui.NewSignal(false)
			zone.OnDragOver(func(_ boardDrag, on bool) { over.Set(on) })
			// 落在道里（而不是某张卡上）＝放到这条道的末尾。
			zone.OnDrop(func(d boardDrag, _ ui.Point) { drop(d, title, "") })
			zone.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(0.5).Mix(s.Palette.Accent.Alpha(0.1), unit(over.Get()))
			}, ui.Snappy).Get))
			zone.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return s.Palette.Border.Alpha(0).Mix(s.Palette.Accent.Alpha(0.5), unit(over.Get())) }, ui.Snappy).Get))
			zone.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(1))).Children(func() {
					ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.NoShrink(true), s.Radius(999), s.Background(heads[i%len(heads)]))
					ui.Text(title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					kit.Chip(func() string { return fmt.Sprint(len(cardsOf(title))) }, s.Palette.TextMuted)
				})
				// Cards share a parent only with cards.
				cards := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				cards.Children(func() {
					ui.For(func() []Task { return cardsOf(title) }, func(task Task) string { return task.ID }, func(task Task) {
						row := kit.Lift(kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(2.5)), s.Cursor(s.CursorGrab), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true})).Focusable().Label(task.Title).
							Drag(boardDrag{grid: gridID, id: task.ID}),
						)
						// 进场延迟按卡片在道里的位次排；这里只读一次下标，不该成为依赖。
						at := ui.Untrack(func() int {
							return slices.IndexFunc(cardsOf(title), func(x Task) bool { return x.ID == task.ID })
						})
						kit.Stagger(cards, row, at).Children(func() { taskFace(task) })
						// 落在卡片上＝插到这张卡前面。
						row.OnDrop(func(d boardDrag, _ ui.Point) { drop(d, title, task.ID) })
					})
					ui.Show(func() bool { return len(cardsOf(title)) == 0 }, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(14)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.BorderStyle(s.Dashed)).Children(func() {
							kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.7)))
						})
					})
				})
				add := kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Width(s.Fill), s.Padding(t.Space(1.5)), s.Radius(t.Radius)))
				addHot := kit.
					Hover(add)

				add.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(addHot.Get())) }, ui.Snappy).Get))
				add.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(addHot.Get())) }, ui.Snappy).Get))
				add.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						glyph("plus", 14)
						ui.Text(o.Add).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					})
				})
				add.OnClick(func() {
					// 加卡的收尾也搬进回调：新的 id 直接落进切片，再推一格版本号。
					id := ""
					for id == "" || taken(id) {
						made++
						id = fmt.Sprint("new-", made)
					}
					j := laneAt(title)
					if j < 0 {
						return
					}
					(*lanes)[j].Cards = append((*lanes)[j].Cards, Task{ID: id, Title: o.New})
					bump()
					sound.Play(sound.Pop)
					kit.Log("Board", "added", "lane", title)
				})
			})
		})
	})
	return root
}

// moveCard moves card id before card before; false if unmoved.
func moveCard(lanes []Lane, id string, to int, before string) bool {
	// 落在自己身上＝没动。不先挡这一条，删掉之后 before 就不在表里了，
	// 后面按「找不到就放到末尾」处理，卡会被莫名其妙甩到队尾。
	if before == id {
		return false
	}
	var task Task
	from, was := -1, -1
	for li := range lanes {
		if i := slices.IndexFunc(lanes[li].Cards, func(t Task) bool { return t.ID == id }); i >= 0 {
			task, from, was = lanes[li].Cards[i], li, i
			lanes[li].Cards = slices.Delete(lanes[li].Cards, i, i+1)
		}
	}
	at := slices.IndexFunc(lanes[to].Cards, func(t Task) bool { return t.ID == before })
	if at < 0 {
		at = len(lanes[to].Cards)
	}
	lanes[to].Cards = slices.Insert(lanes[to].Cards, at, task)
	return from != to || was != at
}

type boardDrag struct {
	grid *int
	id   string
}
