package files

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UploadItem is one upload, its size and completion fraction.
type UploadItem struct {
	Name     string
	Size     int64
	Progress float64
}

// UploadListOptions word the uploads.
type UploadListOptions struct {
	Cancel, Empty, Of, Done string
}

// uploaded is the bytes sent, exact when done, never overflowing.
func uploaded(u UploadItem) int64 {
	f := float64(u.Size) * u.Progress
	if f >= float64(u.Size) {
		return u.Size
	}
	return int64(f)
}

// UploadList shows upload bars with cancel; cue Close.
func UploadList(label string, uploads *[]UploadItem, o UploadListOptions) ui.Element {
	c := ui.Current()
	if label == "" || uploads == nil {
		panic(fmt.Sprintf("files: UploadList %q needs a label and uploads", label))
	}
	seen := map[string]bool{}
	for _, u := range *uploads {
		if u.Name == "" || seen[u.Name] || u.Size < 0 || !(u.Progress >= 0 && u.Progress <= 1) || math.IsInf(u.Progress, 0) {
			panic(fmt.Sprintf("files: UploadList %q upload %q needs a unique name, a size and progress in [0,1]", label, u.Name))
		}
		seen[u.Name] = true
	}
	def(&o.Cancel, "Cancel")
	def(&o.Empty, "No uploads")
	def(&o.Of, "of")
	def(&o.Done, "Done")
	t := ui.Untrack(c.Theme)
	// 列表本身是信号：取消一项要让它重新排，宿主那个切片只是同一份数据的镜像。
	list := ptrSlice(uploads, "upload")
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleList).Label(label)
	root.Children(func() {
		kit.CardHead("cloud-upload", label, func() {
			// 平均完成度跟着列表算：空列表时整颗数字不出现，所以包一层 Dynamic。
			ui.Dynamic(func() {
				items := list.Get()
				if len(items) == 0 {
					return
				}
				total := 0.0
				for _, u := range items {
					total += u.Progress
				}
				kit.Numeric(strconv.Itoa(int(total/float64(len(items))*100+0.5))+"%").Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2))).Children(func() {
			ui.Show(func() bool { return len(list.Get()) == 0 }, func() {
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(3))).Style(kit.Enter).Children(func() {
					ui.Icon(icon.Must("cloud-upload")).Style(s.Width(20), s.Height(20)).Style(s.TextColor(s.Palette.TextMuted))
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
				})
			})
			// 行按名字认领：取消一行只拆那一根，留下的行不重建。
			ui.For(list, func(u UploadItem) string { return u.Name }, func(u UploadItem) {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5)), s.Radius(t.Radius)).Style(rowExit)
				kit.Arrive(row, s.Transform{Y: t.Space(1)}, 0).Children(func() {
					fileTile(FileItem{Name: u.Name}, t.Space(8))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Text(u.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							kit.Numeric(strconv.Itoa(int(u.Progress*100))+"%").Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
						})
						ink := s.Palette.Accent
						if u.Progress == 1 {
							ink = s.Palette.Success
						}
						// 进度是这一轮装配时的快照：宿主想让它动，得推一个新的列表。
						progressBar(func() float64 { return u.Progress }, func() s.Color { return ink })
						ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
							sizeText(uploaded(u)).Style(s.FontSize(t.Rem(0.7)))
							kit.Muted(o.Of).Style(s.FontSize(t.Rem(0.7)))
							sizeText(u.Size).Style(s.FontSize(t.Rem(0.7)))
						})
					})
					if u.Progress == 1 {
						ui.Icon(icon.Must("circle-check")).Style(s.Width(18), s.Height(18)).Style(s.NoShrink(true), s.TextColor(s.Palette.Success)).Label(o.Done + " " + u.Name)
						return
					}
					name := o.Cancel + " " + u.Name
					b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
					bHot := kit.Hover(b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(0.12 * unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Danger, unit(bHot.Get())) }, ui.Snappy).Get)).
						Children(func() { ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)) })
					// 取消就地删：1.0 的视图不再回来收尾，删除得写在点下去的那一刻。
					b.OnClick(func() {
						left := slices.DeleteFunc(slices.Clone(list.Peek()), func(x UploadItem) bool { return x.Name == u.Name })
						list.Set(left)
						sound.Play(sound.Close)
						kit.Log("UploadList", "canceled", "left", len(left))
					})
				})
			})
		})
	})
	return root
}
