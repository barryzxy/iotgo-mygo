package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tone is a message's kind.
type Tone uint8

// The four tones.
const (
	ToneInfo Tone = iota
	ToneSuccess
	ToneWarning
	ToneDanger
)

// alertBox is a tinted box: tone icon, title, body.
func alertBox(tone Tone, title, body string, end func()) ui.Element {
	c := ui.Current()
	if title == "" && body == "" {
		panic("feedback: an alert needs a title or a body")
	}
	t := ui.Untrack(c.Theme)
	col, glyph := look(t, tone)
	root := ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.Background(col.Alpha(0.08)), s.BorderWidth(1), s.BorderColor(col.Alpha(0.3))).Role(ui.RoleStatus).Label(title)
	return root.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(col), s.Margin(t.Space(0.5), 0, 0, 0))
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(1))).Children(func() {
			if title != "" {
				ui.Text(title).Style(s.FontWeight(s.Bold))
			}
			if body != "" {
				ui.Text(body).Style(s.TextColor(t.Text.Mix(col, 0.2)))
			}
		})
		if end != nil {
			end()
		}
	})
}

// Alert is a tinted message box that slides in.
func Alert(tone Tone, title, body string) ui.Element {
	return kit.Arrive(alertBox(tone, title, body, nil), s.Transform{Y: -6}, 0)
}
