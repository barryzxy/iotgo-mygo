package files

import (
	"fmt"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileIconOptions size a FileIcon.
type FileIconOptions struct {
	// Size is the tile's side; zero gives the default.
	Size float32
}

// FileIcon is a tile picked by extension; it swaps.
func FileIcon(name string, o FileIconOptions) ui.Element {
	c := ui.Current()
	if name == "" {
		panic(fmt.Sprintf("files: FileIcon needs a name, got %q", name))
	}
	t := ui.Untrack(c.Theme)
	dimension("FileIcon", &o.Size, t.Space(12))
	f := FileItem{Name: name}
	ink := kindInk(t, f)
	ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(name), "."))
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleImage).Label(name)
	return root.Children(func() {
		fileTile(f, o.Size)
		if ext != "" {
			ui.Text(ext).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold), s.TextColor(ink), s.Padding(0, t.Space(1.5)), s.Radius(999), s.Background(ink.Alpha(0.12)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
		}
	})
}
