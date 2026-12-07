package agent

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContextFile is one file attached to a prompt.
type ContextFile struct {
	Name string
	Size int64
}

// ContextFilesOptions tune the file chips.
type ContextFilesOptions struct {
	Remove, Empty string
}

// fileGlyph picks a Lucide icon by extension.
func fileGlyph(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".go", ".js", ".ts", ".py", ".rs", ".json", ".html", ".css":
		return "file-code"
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg":
		return "file-image"
	case ".csv", ".xlsx", ".tsv":
		return "file-spreadsheet"
	}
	return "file-text"
}

// ContextFiles shows attached files as chips with remove.
func ContextFiles(label string, files *[]ContextFile, o ContextFilesOptions) ui.Element {
	c := ui.Current()
	if label == "" || files == nil {
		panic(fmt.Sprintf("agent: ContextFiles %q needs a label and files", label))
	}
	seen := map[string]bool{}
	for _, f := range *files {
		if f.Name == "" || f.Size < 0 || seen[f.Name] {
			panic(fmt.Sprintf("agent: ContextFiles %q files need unique names and sizes", label))
		}
		seen[f.Name] = true
	}
	def(&o.Remove, "Remove")
	def(&o.Empty, "No files attached")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	delAt := -1
	root.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(*files) == 0 {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			empty := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(empty, s.Transform{}, 0).Children(func() {
				ui.Icon(icon.Must("paperclip")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
			})
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, f := range *files {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(f.Name)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			chip := ui.Row().Style(s.MaxWidth(s.Percent(100)), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(1.5)), s.Radius(t.Radius), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border)).Transition(kit.Pop)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(chip, s.Transform{Scale: 0.8}, time.Duration(i)*40*time.Millisecond)
			var del ui.Element
			chip.Children(func() {
				tile(fileGlyph(f.Name), s.Palette.Accent, t.Space(7))
				ui.Column().Style(s.NoShrink(true)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(48)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(f.Name).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true), s.MaxWidth(t.Space(48)), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					typography.Bytes(f.Size).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted))
				})
				del = kit.Press(ui.ButtonBase().Label(o.Remove+" "+f.Name).Tooltip(o.Remove).Size(t.Space(6), t.Space(6)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
				del.Background(del.AnimateColor("bg", s.Palette.Danger.Alpha(0.15*unit(del.Hovered())), ui.Snappy)).
					TextColor(del.AnimateColor("ink", t.TextMuted.Mix(t.Danger, unit(del.Hovered())), ui.Snappy)).
					Children(func() { ui.Icon(icon.Must("x")).Size(theme.IconSizePx, theme.IconSizePx) })
			})
			if del.Clicked() {
				delAt = i
			}
		}
	})
	if delAt >= 0 {
		*files = slices.Delete(slices.Clone(*files), delAt, delAt+1)
		root.SetChanged()
		sound.Play(sound.Delete)
		kit.Log("ContextFiles", "removed", "left", len(*files))
	}
	return root
}
