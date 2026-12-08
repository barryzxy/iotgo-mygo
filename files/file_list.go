package files

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileSort selects the file list ordering.
type FileSort uint8

// File list orders.
const (
	SortName FileSort = iota
	SortSize
	SortDate
)

// FileListOptions name the columns and word dates.
type FileListOptions struct {
	Name, Size, Date string
	FormatDate       func(t time.Time) string
}

// rowSlide 让行在重排时滑过去而不是瞬移。1.0 里元素级的 Transition 取消了，过渡改成一个
// 样式属性：ui.Animate 说这段路怎么走，Position 点名「位置变了要补间」——换排序时行的
// 先后变了，没有它就会看见整列瞬间换位。行的进场依旧归 kit.Stagger 管。
var rowSlide = ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true})

// FileList shows file rows that sort by column; cue Select.
func FileList(label string, list []FileItem, selected *int, sort *FileSort, o FileListOptions) ui.Element {
	c := ui.Current()
	validFiles("FileList", label, list)
	unique("FileList", label, list)
	if selected == nil || sort == nil || *selected < -1 || *selected >= len(list) || *sort > SortDate {
		panic(fmt.Sprintf("files: FileList %q needs a selection or -1 and a known sort", label))
	}
	def(&o.Name, "Name")
	def(&o.Size, "Size")
	def(&o.Date, "Modified")
	if o.FormatDate == nil {
		o.FormatDate = shortDate
	}
	t := ui.Untrack(c.Theme)
	// 排序与选中都镜像成信号：宿主仍拿着 *FileSort / *int，但界面读的是信号，
	// 点表头、点行才推得动重排和高亮。
	by := ptrValue(sort, "file sort")
	sel := ptrInt(selected)
	// 行序是列表结构，而 1.0 的视图体只跑一轮，所以排序结果做成 memo 交给 ui.For：
	// 换排序时 memo 出新下标序列，For 按 fileKey 认行，重排的是已有元素（rowSlide
	// 因此有位置可补），而不是整列重建。判等按元素，顺序没变就不白重排一轮。
	ordered := ui.NewMemoFunc(func() []int {
		out := make([]int, len(list))
		for i := range out {
			out[i] = i
		}
		want := by.Get()
		slices.SortStableFunc(out, func(a, b int) int {
			fa, fb := list[a], list[b]
			if fa.Dir != fb.Dir {
				return cmp.Compare(unit(fb.Dir), unit(fa.Dir))
			}
			switch want {
			case SortSize:
				return cmp.Compare(fa.Size, fb.Size)
			case SortDate:
				return fa.Modified.Compare(fb.Modified)
			}
			return cmp.Compare(fa.Name, fb.Name)
		})
		return out
	}, func(a, b []int) bool { return slices.Equal(a, b) })
	sizeW, dateW := t.Space(18), t.Space(26)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleList).Label(label)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			for _, h := range []struct {
				name  string
				sort  FileSort
				width float32
			}{{o.Name, SortName, 0}, {o.Size, SortSize, sizeW}, {o.Date, SortDate, dateW}} {

				// 表头一共三颗，永增永删，所以这里保留普通 for；「这一列是不是当前排序」
				// 才是要跟着信号走的东西，收成取值函数，选中态、字色、箭头透明度都读它。
				on := func() bool { return by.Get() == h.sort }
				b := kit.Press(ui.ButtonBase().Label(h.name).Style(s.Padding(t.Space(0.5), t.Space(1)), s.Radius(t.Radius)).Checked(on)).Key(h.sort)
				bHot := kit.Hover(b)

				if h.width > 0 {
					b.Style(s.Width(h.width)).Style(s.Shrink(0))
				} else {
					b.Style(s.Grow(1)).Style(s.MinWidth(0)).Style(s.Padding(t.Space(0.5), t.Space(1), t.Space(0.5), t.Space(10)))
				}
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(on() || bHot.Get())) }, ui.Snappy).Get))
				b.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						ui.Text(h.name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
						arrow := ui.Icon(icon.Must("arrow-down")).Style(s.Width(12), s.Height(12))
						// 箭头不再是「元素上挂一个叫 on 的补间」，而是一条跟着排序信号的
						// Animated：ui.AnimateTo 起始就落在目标值上，之后每次换排序才走一段。
						arrow.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)))
					})
				})
				b.OnClick(func() {
					if !on() {
						by.Set(h.sort)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("FileList", "sorted", "sort", int(h.sort))
					}
				})
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).FocusGroup(ui.Vertical).Children(func() {
			// Stagger 要的是「第几行」，而 ui.For 只把条目交给行函数，所以自己数挂载次序：
			// 首轮装配就是 0..n-1，之后新挂的行只会拿到更大的数、不再挤进前八行的排队，
			// 正是 kit.Stagger 在 1.0 里退化成的语义。
			k := 0
			ui.For(ordered.Get, func(i int) string { return fileKey(list[i]) }, func(i int) {
				f := list[i]
				on := func() bool { return sel.Get() == i }
				row := kit.Press(ui.ButtonBase().Label(f.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius)).Checked(on)).Style(rowSlide)
				rowHot := kit.Hover(row)
				kit.Stagger(root, row, k).Key(fileKey(f))
				k++

				// 底色取主题字段而不是 s.Palette.*：调色板里的引用参与 Mix 会被当成黑色算，
				// 悬停与选中叠出来的那层灰于是发黑。
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.SurfaceHover.Alpha(unit(rowHot.Get())).Mix(t.Accent.Alpha(0.12), unit(on()))
				}, ui.Snappy).Get))
				row.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						fileTile(f, t.Space(7))
						// 选中加粗不再靠「建元素时 if 一下」：那只反映装配那一轮的状态，点了
						// 别的行名字也不会变回去。字重改成读选中信号的取值函数。
						ui.Text(f.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true),
							s.FontWeight(func() s.Weight {
								if on() {
									return s.Bold
								}
								return s.Regular
							}))
						size := ui.Box().Style(s.Width(sizeW), s.NoShrink(true))
						size.Children(func() {
							if f.Dir {
								kit.Muted("—").Style(s.FontSize(t.Rem(0.8)))
							} else {
								sizeText(f.Size)
							}
						})
						kit.Muted(o.FormatDate(f.Modified)).Style(s.FontSize(t.Rem(0.8)), s.Width(dateW), s.NoShrink(true), s.SingleLine(true))
					})
				})
				row.OnClick(func() {
					if !on() {
						sel.Set(i)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("FileList", "selected", "index", i)
					}
				})
			})
		})
	})
	return root
}
