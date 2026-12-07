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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Role(ui.RoleList).Label(label)
	root.Children(func() {
		for i, f := range list {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(fileKey(f))
			on := i == *selected
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tile := kit.Press(ui.ButtonBase().Label(f.Name).Style(s.Direction(s.Vertical), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(2)), s.Radius(t.Radius)).Checked(on))
			kit.Lift(tile)
			kit.Stagger(root, tile, i)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			tile.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(tile.Hovered())).Mix(s.Palette.Accent.Alpha(0.1), unit(on))
			}, ui.Snappy).Get))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			tile.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
			tile.Children(func() {
				fileTile(f, t.Space(12))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(f.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextAlign(s.Center), s.Width(s.Fill), s.SingleLine(true))
				if f.Dir {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Folder).Style(s.FontSize(t.Rem(0.7)))
				} else {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					sizeText(f.Size).Style(s.FontSize(t.Rem(0.7)))
				}
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			tile.OnClick(func() {
				if !on {
					*selected = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("FileGrid", "selected", "index", i)
				}
			})
		}
	})
	return root
}
