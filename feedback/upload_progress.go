package feedback

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Upload is a file name and progress, 0 to 1.
type Upload struct {
	Name     string
	Progress float64
}

func validateUploads(uploads []Upload) {
	names := make([]string, len(uploads))
	for i, u := range uploads {
		fraction("UploadProgress", u.Progress)
		if u.Name == "" || slices.Contains(names[:i], u.Name) {
			panic("feedback: UploadProgress needs distinct file names")
		}
		names[i] = u.Name
	}
}

// UploadProgress is file rows with bars that come and go.
func UploadProgress(uploads func() []Upload) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	validateUploads(uploads())
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	return root.Children(func() {
		ui.DynamicOn(func() string {
			list := uploads()
			var key string
			for _, u := range list {
				key += u.Name + fmt.Sprintf(":%.4f;", u.Progress)
			}
			return key
		}, func(string) {
			list := uploads()
			validateUploads(list)
			for _, u := range list {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Key(u.Name)
				kit.Arrive(row, s.Transform{Y: t.Space(2)}, 0).Style(rowMotion).Children(func() {
					glyph, tint := "file", s.Palette.TextMuted
					if u.Progress == 1 {
						glyph, tint = "circle-check", s.Palette.Success
					}
					ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(tint)).ContentTransition(ui.ContentTransition{})
					ui.Column().Style(s.Grow(1), s.Gap(t.Space(1))).Children(func() {
						ui.Row().Children(func() {
							ui.Text(u.Name).Style(s.Grow(1), s.MaxLines(1))
							kit.Numeric(fmt.Sprintf("%.0f%%", u.Progress*100)).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.85)))
						})
						name := u.Name
						Progress(name, func() float64 {
							for _, up := range uploads() {
								if up.Name == name {
									return up.Progress
								}
							}
							return 0
						})
					})
				})
			}
		})
	})
}
