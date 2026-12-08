package project

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Subtask is one checklist item.
type Subtask struct {
	Title string
	Done  bool
}

// SubtasksOptions word the list; Count takes done and total.
type SubtasksOptions struct{ Title, Count string }

// Subtasks shows a checklist with done count bar; cue Toggle.
func Subtasks(items *[]Subtask, o SubtasksOptions) ui.Element {
	c := ui.Current()
	if items == nil || len(*items) == 0 {
		panic("project: Subtasks needs items")
	}
	names := make([]string, len(*items))
	for i, item := range *items {
		names[i] = item.Title
	}
	unique("Subtasks", names)
	def(&o.Title, "Subtasks")
	def(&o.Count, "%d of %d")
	t := ui.Untrack(c.Theme)
	// 视图在 1.0 只装配一次：勾选改的是宿主切片，计数、进度与每行的脸色都读
	// 这条版本号或行内信号，改完推一格屏幕才跟着换。
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	// tally 现算勾了几条，计数与进度条共用；开头读 rev 才让绑定把版本号记成依赖。
	tally := func() (done int, ink s.Color) {
		rev.Get()
		for _, item := range *items {
			if item.Done {
				done++
			}
		}
		if done == len(*items) {
			return done, s.Palette.Success
		}
		return done, s.Palette.Accent
	}
	// at 按标题现查下标：宿主换过顺序之后，装配那一轮记下的下标就不作数了。
	at := func(title string) int {
		return slices.IndexFunc(*items, func(item Subtask) bool { return item.Title == title })
	}
	root := card()
	root.Children(func() {
		kit.CardHead("list-checks", o.Title, func() {
			// 计数与墨色一起随 rev 重做：1.0 的 Chip 是被动件，颜色定在构造时。
			ui.Dynamic(func() {
				done, ink := tally()
				kit.Chip(fmt.Sprintf(o.Count, done, len(*items)), ink)
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(3), t.Space(3), t.Space(1), t.Space(3))).Children(func() {
			progressOf(func() float64 {
				done, _ := tally()
				return float64(done) / float64(len(*items))
			}, func() s.Color {
				_, ink := tally()
				return ink
			})
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1)))
		list.Children(func() {
			// 行按标题认，宿主换序时行跟着挪；勾选走行内信号，行本身不重建。
			ui.For(func() []string {
				rev.Get()
				out := make([]string, len(*items))
				for i, item := range *items {
					out[i] = item.Title
				}
				return out
			}, func(title string) string { return title }, func(title string) {
				i := at(title)
				if i < 0 {
					return
				}
				done := ui.NewSignal((*items)[i].Done)
				row := kit.Press(ui.ButtonBase().Label(title).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(done.Get)).Key(title)
				rowHot := kit.
					Hover(row)

				row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(0.7 * unit(rowHot.Get())) }, ui.Snappy).Get))
				kit.Stagger(list, row, ui.Untrack(func() int { return at(title) })).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						box := ui.Box().Style(s.Width(t.Space(4.5)), s.Height(t.Space(4.5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(1)), s.TextColor(s.Palette.AccentText))
						box.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Success, unit(done.Get())) }, ui.Snappy).Get))
						box.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Success.Alpha(unit(done.Get())) }, ui.Snappy).Get)).Children(func() {
							ui.Show(done.Get, func() {
								kit.Arrive(glyph("check", 12), s.Transform{Scale: 0.4}, 0).Key("check")
							})
						})
						ui.Text(title).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.Strikethrough(done.Get), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.TextMuted, unit(done.Get())) }, ui.Snappy).Get))
					})
				})
				row.OnClick(func() {
					on := !done.Peek()
					done.Set(on)
					if j := at(title); j >= 0 {
						(*items)[j].Done = on
					}
					bump()
					sound.Play(sound.Toggle)
					kit.Log("Subtasks", "toggled", "title", title, "done", on)
				})
			})
		})
	})
	return root
}
