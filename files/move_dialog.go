package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"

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
	t := c.Theme()
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleDialog).Label(label)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2), Scale: 0.98}, 0)
	root.Children(func() {
		kit.CardHead("folder-input", o.Title, nil)
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).FocusGroup(ui.Vertical).Role(ui.RoleTree).Children(func() {
			for i, folder := range folders {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(folder)
				depth := strings.Count(folder, "/")
				name := folder[strings.LastIndex(folder, "/")+1:]
				on := i == *target
				// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := kit.Press(ui.ButtonBase().Label(folder).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Radius(t.Radius), s.Padding(t.Space(1.25), t.Space(2), t.Space(1.25), t.Space(2)+float32(depth)*t.Space(5))).Checked(on).
					Role(ui.RoleTreeItem))
				kit.Stagger(root, row, i)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(row.Hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(on)), ui.Snappy))
				row.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						glyph, ink := "folder", s.Palette.Warning
						if on {
							glyph, ink = "folder-open", s.Palette.Accent
						}
						ui.Icon(icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx).Style(s.NoShrink(true), s.TextColor(ink)).ContentTransition(ui.ContentTransition{})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						txt := ui.Text(name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						if on {
							// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
							txt.Bold()
						}
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if row.Clicked() && !on {
					*target = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("MoveDialog", "target", "index", i)
				}
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			to := ""
			if *target >= 0 {
				to = fmt.Sprintf(o.To, folders[*target])
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(to).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			c.Key("move")
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			move = kit.Press(ui.ButtonBase().Label(o.Move).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius))).Disabled(*target < 0)
			move.Background(move.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(move.Hovered())), ui.Snappy)).TextColor(s.Palette.AccentText).
				Children(func() { ui.Text(o.Move).Style(s.FontWeight(s.Bold), s.NoShrink(true)) })
		})
	})
	if move.Clicked() && *target >= 0 {
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("MoveDialog", "moved", "target", *target)
	}
	return root, move
}
