package project

import (
	"fmt"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChecklistItem is one editable checklist item; ID is unique.
type ChecklistItem struct {
	ID, Title string
	Done      bool
}

// ChecklistOptions word the card; Toggle formats each box's label.
type ChecklistOptions struct{ Title, Count, Add, NewItem, Toggle, Empty string }

// Checklist edits a checklist; cue Toggle, Pop.
func Checklist(items *[]ChecklistItem, o ChecklistOptions) ui.Element {
	c := ui.Current()
	if items == nil {
		panic("project: Checklist needs items")
	}
	def(&o.Title, "Checklist")
	def(&o.Count, "%d of %d")
	def(&o.Add, "Add item")
	def(&o.NewItem, "New item")
	def(&o.Toggle, "Toggle %s")
	def(&o.Empty, "No items yet")
	ids := make([]string, len(*items))
	for i, item := range *items {
		if item.Title == "" {
			panic(fmt.Sprintf("project: Checklist %q item %q is empty", o.Title, item.ID))
		}
		ids[i] = item.ID
	}
	unique("Checklist", ids)
	t := ui.Untrack(c.Theme)
	// 视图在 1.0 只装配一次，回调改的是宿主切片：列表、计数与空态都读这条
	// 版本号，改完推一格，屏幕上才跟着换。
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	// tally 每次都从宿主切片现算勾了几条，计数与进度条共用一份；开头读 rev，
	// 让念它的绑定（Chip、进度条）把这条版本号记成依赖。
	tally := func() (done int, ink s.Color) {
		rev.Get()
		for _, item := range *items {
			if item.Done {
				done++
			}
		}
		if len(*items) > 0 && done == len(*items) {
			return done, s.Palette.Success
		}
		return done, s.Palette.Accent
	}
	root := card()
	made := 0
	// at 每次现查宿主切片里的下标：回调里别的事可能已经换过顺序或删过条目，
	// 按 ID 找才点得准当场看见的那一行。
	at := func(id string) int {
		return slices.IndexFunc(*items, func(item ChecklistItem) bool { return item.ID == id })
	}
	root.Children(func() {
		kit.CardHead("list-checks", o.Title, func() {
			// 计数与墨色一起随 rev 重做：1.0 的 Chip 是被动件，颜色定在构造时。
			ui.Dynamic(func() {
				done, ink := tally()
				kit.Chip(fmt.Sprintf(o.Count, done, len(*items)), ink)
			})
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(2.5), t.Space(2)))
		list.Children(func() {
			// 进度条不进 Dynamic：条子自己念着 rev，目标一挪填充滑过去，不重建。
			ui.Box().Style(s.Width(s.Fill), s.Padding(0, t.Space(1), t.Space(1.5), t.Space(1))).Children(func() {
				progressOf(func() float64 {
					done, _ := tally()
					if len(*items) == 0 {
						return 0
					}
					return float64(done) / float64(len(*items))
				}, func() s.Color {
					_, ink := tally()
					return ink
				})
			})
			ui.Show(func() bool {
				rev.Get()
				return len(*items) == 0
			}, func() {
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.Padding(t.Space(1.5), t.Space(1)))
			})
			rows := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Key("rows")
			rows.Children(func() {
				// 列表按 ID 认行，宿主里换了顺序行也跟着挪；宿主切片只换自己那一条，
				// 行内勾选与编辑都走信号，行不重建，进场动画也就不会重播。
				ui.For(func() []string {
					rev.Get()
					out := make([]string, len(*items))
					for i, item := range *items {
						out[i] = item.ID
					}
					return out
				}, func(id string) string { return id }, func(id string) {
					i := at(id)
					if i < 0 {
						return
					}
					item := (*items)[i]
					// EditableText 在 1.0 只认信号：标题与勾选各一条，控件写信号，
					// 信号再抄回宿主切片；空标题就地退回切片里上一次的值。
					title, done := ui.NewSignal(item.Title), ui.NewSignal(item.Done)
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1)), s.Radius(t.Radius))
					kit.Stagger(rows, row, i).Children(func() {
						box := kit.Press(ui.ButtonBase().Label(func() string { return fmt.Sprintf(o.Toggle, title.Get()) }).Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(1.25))).Checked(done.Get))
						boxHot := kit.Hover(
							box)

						box.Style(s.Background(ui.AnimateColorTo(func() s.Color {
							return t.Background.Mix(t.SurfaceHover, unit(boxHot.Get())).Mix(t.Success, unit(done.Get()))
						}, ui.Snappy).Get))
						box.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Success, unit(done.Get())) }, ui.Snappy).Get))
						box.Children(func() {
							ui.Show(done.Get, func() {
								kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.AccentText)), s.Transform{Scale: 0.4}, 0)
							})
						})
						box.OnClick(func() {
							on := !done.Peek()
							done.Set(on)
							if j := at(id); j >= 0 {
								(*items)[j].Done = on
							}
							bump()
							sound.Play(sound.Toggle)
							kit.Log("Checklist", "toggled", "id", id, "done", on)
						})
						// 划线与灰字是「完成」态的两副面孔，都跟着 done 信号走：
						// 1.0 里它们都是样式属性，直接写进 Style 即可。
						edit := ui.EditableText(title).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.Strikethrough(done.Get))
						edit.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.TextMuted, unit(done.Get())) }, ui.Snappy).Get))
						edit.OnChange(func() {
							next := strings.TrimSpace(title.Get())
							j := at(id)
							if next == "" {
								if j >= 0 {
									title.Set((*items)[j].Title)
								}
								kit.Log("Checklist", "empty rejected")
								return
							}
							if j >= 0 {
								(*items)[j].Title = next
							}
							sound.Play(sound.Pop)
							kit.Log("Checklist", "edited", "id", id)
						})
					})
				})
			})
			add := kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(1)), s.Radius(t.Radius))).Key("add")
			addHot := kit.
				Hover(add)

			add.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(addHot.Get())) }, ui.Snappy).Get))
			add.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(addHot.Get())) }, ui.Snappy).Get))
			add.Children(func() {
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					glyph("plus", 16)
					ui.Text(o.Add).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			})
			add.OnClick(func() {
				id := ""
				for id == "" || at(id) >= 0 {
					made++
					id = fmt.Sprint("new-", made)
				}
				*items = append(*items, ChecklistItem{ID: id, Title: o.NewItem})
				bump()
				sound.Play(sound.Pop)
				kit.Log("Checklist", "added", "count", len(*items))
			})
		})
	})
	return root
}
