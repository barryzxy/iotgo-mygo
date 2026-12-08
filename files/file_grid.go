package files

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileGridOptions word a folder's tile.
type FileGridOptions struct {
	Folder string
}

// FileGrid shows files as selectable icon tiles; cue Select.
func FileGrid(label string, list []FileItem, selected *int, o FileGridOptions) ui.Element {
	c := ui.Current()
	validFiles("FileGrid", label, list)
	unique("FileGrid", label, list)
	if selected == nil || *selected < -1 || *selected >= len(list) {
		panic(fmt.Sprintf("files: FileGrid %q needs a selection or -1", label))
	}
	def(&o.Folder, "Folder")
	t := ui.Untrack(c.Theme)
	// 选中镜像成信号：1.0 的视图体只跑一轮，画面上「哪一格是亮的」必须绑着信号，
	// 点一下才推得动。宿主 *int 仍照旧拿得到结果。
	sel := ptrInt(selected)
	root := ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Role(ui.RoleList).Label(label)
	root.Children(func() {
		for i, f := range list {

			on := func() bool { return sel.Get() == i }
			tile := kit.Press(ui.ButtonBase().Label(f.Name).Style(s.Direction(s.Vertical), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(fileKey(f))
			tileHot := kit.Hover(tile)

			kit.Lift(tile)
			kit.Stagger(root, tile, i)
			tile.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(tileHot.Get())).Mix(s.Palette.Accent.Alpha(0.1), unit(on()))
			}, ui.Snappy).Get))
			tile.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
			tile.Children(func() {
				fileTile(f, t.Space(12))
				ui.Text(f.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextAlign(s.Center), s.Width(s.Fill), s.SingleLine(true))
				if f.Dir {
					kit.Muted(o.Folder).Style(s.FontSize(t.Rem(0.7)))
				} else {
					sizeText(f.Size).Style(s.FontSize(t.Rem(0.7)))
				}
			})
			tile.OnClick(func() {
				if !on() {
					sel.Set(i)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("FileGrid", "selected", "index", i)
				}
			})
		}
	})
	return root
}
