package files

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MoveDialogOptions word the dialog.
type MoveDialogOptions struct {
	Title, Move string
	// To words the chosen target, "%s" taking its path.
	To string
}

// MoveDialog chooses a target folder from a tree; cue Drop.
func MoveDialog(label string, folders []string, target *int, o MoveDialogOptions) (root, move ui.Element) {
	c := ui.Current()
	if label == "" || len(folders) == 0 || target == nil || *target < -1 || *target >= len(folders) {
		panic(fmt.Sprintf("files: MoveDialog %q needs folders and a target or -1", label))
	}
	seen := map[string]bool{}
	for _, f := range folders {
		if f == "" || seen[f] || strings.HasPrefix(f, "/") || strings.HasSuffix(f, "/") {
			panic(fmt.Sprintf("files: MoveDialog %q needs unique relative folder paths", label))
		}
		seen[f] = true
	}
	def(&o.Title, "Choose a destination")
	def(&o.Move, "Move")
	def(&o.To, "Move to %s")
	// 目标索引是宿主的整数指针，镜像成信号：每行自判选中，页脚跟着它重画。
	sel := ptrInt(target)
	t := ui.Untrack(c.Theme)
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleDialog).Label(label)
	kit.Arrive(root, s.Transform{Y: t.Space(2), Scale: 0.98}, 0)
	root.Children(func() {
		kit.CardHead("folder-input", o.Title, nil)
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).FocusGroup(ui.Vertical).Role(ui.RoleTree).Children(func() {
			for i, folder := range folders {
				i, folder := i, folder
				depth := strings.Count(folder, "/")

				name := folder[strings.LastIndex(folder, "/")+1:]
				on := func() bool { return sel.Get() == i }
				row := kit.Press(ui.ButtonBase().Label(folder).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Radius(t.Radius), s.Padding(t.Space(1.25), t.Space(2), t.Space(1.25), t.Space(2)+float32(depth)*t.Space(5))).Checked(on).
					Role(ui.RoleTreeItem)).Key(folder)
				rowHot := kit.Hover(row)
				kit.Stagger(root, row, i)
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(rowHot.Get())).Mix(s.Palette.Accent.Alpha(0.12), unit(on()))
				}, ui.Snappy).Get))
				row.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						// 图标与字重都随选中变，交给 Dynamic 在信号变化时重画。
						ui.Dynamic(func() {
							glyph, ink := "folder", s.Palette.Warning
							if on() {
								glyph, ink = "folder-open", s.Palette.Accent
							}
							ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true), s.TextColor(ink)).ContentTransition(ui.ContentTransition{})
						})
						txt := ui.Text(name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						txt.Style(s.Dynamic(func() s.Attr {
							if on() {
								return s.FontWeight(s.Bold)
							}
							return s.Attr{}
						}))
					})
				})
				row.OnClick(func() {
					if !on() {
						sel.Set(i)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("MoveDialog", "target", "index", i)
					}
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Dynamic(func() {
				to := ""
				if i := sel.Get(); i >= 0 {
					to = fmt.Sprintf(o.To, folders[i])
				}
				kit.Muted(to).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
			move = kit.Press(ui.ButtonBase().Label(o.Move).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius))).Disabled(func() bool { return sel.Get() < 0 }).Key("move")
			moveHot := kit.Hover(move)
			move.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(moveHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).
				Children(func() { ui.Text(o.Move).Style(s.FontWeight(s.Bold), s.NoShrink(true)) })
		})
	})
	move.OnClick(func() {
		if i := sel.Peek(); i >= 0 {
			root.SetChanged()
			sound.Play(sound.Drop)
			kit.Log("MoveDialog", "moved", "target", i)
		}
	})
	return root, move
}
