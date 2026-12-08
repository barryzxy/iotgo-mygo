package files

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileSearchOptions word the search.
type FileSearchOptions struct {
	Placeholder, Empty, All string
}

// FileSearch filters files by name and type; cue Select.
func FileSearch(label string, list []FileItem, query, kind *string, selected *int, o FileSearchOptions) ui.Element {
	c := ui.Current()
	validFiles("FileSearch", label, list)
	unique("FileSearch", label, list)
	if query == nil || kind == nil || selected == nil || *selected < -1 || *selected >= len(list) {
		panic(fmt.Sprintf("files: FileSearch %q needs bound search values", label))
	}
	def(&o.Placeholder, "Search files")
	def(&o.Empty, "No files match")
	def(&o.All, "All")
	t := ui.Untrack(c.Theme)
	counts := map[string]int{}
	var kinds []string
	for _, f := range list {
		ext := strings.ToLower(filepath.Ext(f.Name))
		if ext == "" {
			continue
		}
		if counts[ext] == 0 {
			kinds = append(kinds, ext)
		}
		counts[ext]++
	}
	// 查询词、类型、选中项都镜像成信号：1.0 的视图体只跑一轮，直接读 *query/*kind
	// 只是装配那一刻的快照，之后再打字、再点类型 chip 都推不动列表。搜索框直接用
	// ui.SearchField 接我们自己那份信号，「边打边过滤」和控件读的才是同一份。
	q := ptrString(query)
	by := ptrString(kind)
	sel := ptrInt(selected)
	// 命中下标是列表结构，做成 memo 交给 ui.For：换词换类型时重算，For 按 fileKey
	// 认行，删掉不再命中的行、留下仍在的（它们不会重放进场动画）。
	hits := ui.NewMemoFunc(func() []int {
		word := strings.TrimSpace(q.Get())
		want := by.Get()
		out := make([]int, 0, len(list))
		for i, f := range list {
			if want != "" && !strings.EqualFold(filepath.Ext(f.Name), want) {
				continue
			}
			if word != "" {
				if lo, _ := kit.IndexFold(f.Name, word); lo < 0 {
					continue
				}
			}
			out = append(out, i)
		}
		return out
	}, func(a, b []int) bool { return slices.Equal(a, b) })
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.SearchField(q).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.Width(s.Fill)).OnChange(func() {
				root.SetChanged()
			})
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Children(func() {
				for _, k := range append([]string{""}, kinds...) {
					name, n := k, counts[k]
					if k == "" {
						name, n = o.All, len(list)
					}
					// 类型 chip 永增永删，所以保留普通 for；「这一类是不是当前筛选」才是
					// 要跟着信号走的东西，收成取值函数，chip 的选中态、配色、点击判断都读它。
					on := func() bool { return by.Get() == k }
					// 键给控件自己：1.0 的 Key 是元素上的方法，不再由 Context 代持。
					chip := kit.Press(ui.ButtonBase().Label(name).Style(s.Padding(t.Space(0.75), t.Space(2.5)), s.Radius(999)).Checked(on)).Key("kind" + k)
					chipHot := kit.Hover(
						chip)

					chip.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Surface.Mix(t.SurfaceHover, unit(chipHot.Get())).Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
					chip.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.AccentText, unit(on())) }, ui.Snappy).Get))
					chip.Children(func() {
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Text(name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
							kit.Numeric(strconv.Itoa(n)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true)).Style(ui.LiveOpacity(0.7))
						})
					})
					chip.OnClick(func() {
						if !on() {
							by.Set(k)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("FileSearch", "filter", "kind", k)
						}
					})
				}
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).FocusGroup(ui.Vertical).Role(ui.RoleList).Children(func() {
			// Stagger 要的是「第几行」，而 ui.For 只把条目交给行函数，所以自己数挂载
			// 次序：首轮装配是 0..n-1，之后新挂的行只拿到更大的数，不会挤进前八行的排队。
			k := 0
			ui.For(hits.Get, func(i int) string { return fileKey(list[i]) }, func(i int) {
				f := list[i]
				on := func() bool { return sel.Get() == i }
				row := kit.Press(ui.ButtonBase().Label(f.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(fileKey(f))
				rowHot := kit.Hover(row)

				kit.Stagger(root, row, k)
				k++
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(rowHot.Get())).Mix(s.Palette.Accent.Alpha(0.12), unit(on()))
				}, ui.Snappy).Get))
				row.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						fileTile(f, t.Space(7))
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							// 高亮段跟着查询词走：行按 key 留着，重画的是这段 span，不是整行。
							ui.Spans(func() []ui.Span {
								lo, hi := kit.IndexFold(f.Name, strings.TrimSpace(q.Get()))
								return kit.Marked(t, f.Name, lo, hi)
							}).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
							if f.Path != "" {
								kit.Muted(f.Path).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.SingleLine(true))
							}
						})
						sizeText(f.Size).Style(s.FontSize(t.Rem(0.75)))
					})
				})
				row.OnClick(func() {
					if !on() {
						sel.Set(i)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("FileSearch", "selected", "index", i)
					}
				})
			})
			ui.Show(func() bool { return len(hits.Get()) == 0 }, func() {
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(4))).Style(kit.Enter).Children(func() {
					ui.Icon(icon.Must("search-x")).Style(s.Width(20), s.Height(20)).Style(s.TextColor(s.Palette.TextMuted))
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
				})
			})
		})
	})
	return root
}
