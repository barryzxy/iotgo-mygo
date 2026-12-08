package input

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileNameFieldOptions tune a FileNameField.
type FileNameFieldOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// FileNameField edits a name while its extension stays fixed.
func FileNameField(label string, name *string, extension string, o FileNameFieldOptions) ui.Element {
	c := ui.Current()
	if name == nil || strings.TrimSpace(extension) == "" {
		panic("input: FileNameField needs a name and extension")
	}
	extension = strings.TrimPrefix(extension, ".")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		row.Children(func() {
			sig_name := ptrString(name)
			in := ui.TextInputBase(sig_name).Placeholder(o.Placeholder).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3)))
			wireChanged(root, in, nil)
			kit.Muted("." + extension).Style(s.Padding(t.Space(2), t.Space(3), t.Space(2), 0))
		})
	})
}
