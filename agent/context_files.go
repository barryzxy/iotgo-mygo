package agent

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
	t := ui.Untrack(ui.Current().Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	gen := listGen()
	root.Children(func() {
		ui.DynamicOn(gen.Get, func(int) {
			if len(*files) == 0 {
				empty := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				kit.Arrive(empty, s.Transform{}, 0).Children(func() {
					ui.Icon(icon.Must("paperclip")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
				})
				return
			}
			for i, f := range *files {
				chip := ui.Row().Style(s.MaxWidth(s.Percent(100)), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(1.5)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), kit.Pop).Key(f.Name)
				kit.Arrive(chip, s.Transform{Scale: 0.8}, time.Duration(i)*40*time.Millisecond)
				chip.Children(func() {
					tile(fileGlyph(f.Name), s.Palette.Accent, t.Space(7))
					ui.Column().Style(s.NoShrink(true)).Children(func() {
						ui.Text(f.Name).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true), s.MaxWidth(t.Space(48)), s.SingleLine(true))
						typography.Bytes(f.Size).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted))
					})
					del := kit.Press(ui.ButtonBase().Label(o.Remove+" "+f.Name).Tooltip(o.Remove).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
					delHot := wireHover(del)
					del.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(0.15 * unit(delHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Danger, unit(delHot.Get())) }, ui.Snappy).Get)).
						Children(func() { ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
					idx := i
					del.OnClick(func() {
						*files = slices.Delete(slices.Clone(*files), idx, idx+1)
						bumpList(gen)
						root.SetChanged()
						sound.Play(sound.Delete)
						kit.Log("ContextFiles", "removed", "left", len(*files))
					})
				})
			}
		})
	})
	return root
}
