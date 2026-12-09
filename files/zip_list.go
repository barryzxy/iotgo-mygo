package files

import (
	"fmt"
	"math"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ZipEntry is one archived file and its compressed size.
type ZipEntry struct {
	Name             string
	Size, Compressed int64
}

// ZipListOptions word an entry's details.
type ZipListOptions struct {
	Compressed, Original string
}

// ZipList lists archive entries; one opens its sizes; cue Toggle.
func ZipList(label string, entries []ZipEntry, opened *int, o ZipListOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(entries) == 0 || opened == nil || *opened < -1 || *opened >= len(entries) {
		panic(fmt.Sprintf("files: ZipList %q needs entries and an open index or -1", label))
	}
	var total, packed int64
	seen := map[string]bool{}
	for _, e := range entries {
		if e.Name == "" || seen[e.Name] || e.Size < 0 || e.Compressed < 0 {
			panic(fmt.Sprintf("files: ZipList %q needs unique named entries with sizes", label))
		}
		if e.Size > math.MaxInt64-total || e.Compressed > math.MaxInt64-packed {
			panic(fmt.Sprintf("files: ZipList %q totals exceed int64", label))
		}
		seen[e.Name] = true
		total, packed = total+e.Size, packed+e.Compressed
	}
	def(&o.Compressed, "Compressed")
	def(&o.Original, "Original")
	t := ui.Untrack(c.Theme)
	// 展开项镜像成信号：点行只写信号，行与折叠体各自绑在同一处。
	openSig := ptrInt(opened)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleList).Label(label)
	root.Children(func() {
		kit.CardHead("archive", label, func() {
			sizeText(packed).Style(s.FontSize(t.Rem(0.75)))
			kit.Chip(ratio(total, packed), s.Palette.Success)
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).Children(func() {
			for i, e := range entries {
				i, e := i, e
				on := func() bool { return openSig.Get() == i }
				col := ui.Column().Style(s.Width(s.Fill)).Key(e.Name)

				kit.Stagger(root, col, i).Children(func() {
					row := kit.Press(ui.ButtonBase().Label(e.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius)).Expanded(on))
					rowHot := kit.Hover(row)

					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.SurfaceHover.Alpha(unit(rowHot.Get())).Mix(s.Palette.Accent.Alpha(0.1), unit(on()))
					}, ui.Snappy).Get))
					row.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ch := ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
							// 箭头跟着展开补间转，属性因此要交给函数而不是定值。
							turn := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
							ch.Style(s.Rotate(func() float32 { return 90 * turn.Get() }))
							fileTile(FileItem{Name: e.Name}, t.Space(6))
							ui.Text(e.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							sizeText(e.Size)
						})
					})
					layout.Collapse(on, func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(1.5), t.Space(3), t.Space(2), t.Space(12))).Children(func() {
							detail := func(name string, bytes int64, share float64, ink s.Color) {
								ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
									kit.Muted(name).Style(s.FontSize(t.Rem(0.75)), s.Width(t.Space(20)), s.NoShrink(true))
									ui.Box().Style(s.Grow(1)).Children(func() { progressBar(func() float64 { return share }, func() s.Color { return ink }) })
									sizeText(bytes).Style(s.FontSize(t.Rem(0.75)), s.Width(t.Space(14)), s.NoShrink(true))
								})
							}
							share := 0.0
							if e.Size > 0 {
								share = min(1, float64(e.Compressed)/float64(e.Size))
							}
							detail(o.Original, e.Size, 1, s.Palette.Border)
							detail(o.Compressed, e.Compressed, share, s.Palette.Success)
						})
					})
					row.OnClick(func() {
						if on() {
							openSig.Set(-1)
						} else {
							openSig.Set(i)
						}
						sound.Play(sound.Toggle)
						kit.Log("ZipList", "toggled", "index", openSig.Peek())
					})
				})
			}
		})
	})
	return root
}

// ratio words how much packed shrank, as "−62%".
func ratio(total, packed int64) string {
	if total <= 0 || packed >= total {
		return "0%"
	}
	return "−" + strconv.Itoa(int(100*(1-float64(packed)/float64(total))+0.5)) + "%"
}
