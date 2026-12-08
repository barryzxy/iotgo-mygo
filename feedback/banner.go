package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BannerOptions tune a Banner.
type BannerOptions struct {
	// Tone colors the bar; ToneInfo when zero.
	Tone Tone
	// Close names the close button; "Dismiss" when empty.
	Close string
}

// Banner is a full-width bar that slides down.
func Banner(message, action string, open *ui.Signal[bool], o BannerOptions) (root, act ui.Element) {
	c := ui.Current()
	if message == "" || open == nil {
		panic("feedback: Banner needs a message and open state")
	}
	if o.Close == "" {
		o.Close = "Dismiss"
	}
	t := ui.Untrack(c.Theme)
	col, glyph := look(t, o.Tone)
	root = ui.Column().Style(s.Width(s.Fill), s.Overflow(s.ClipY))
	root.Children(func() {
		ui.Show(open, func() {
			bar := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetRow.Pad()), s.Background(col.Alpha(0.12)), s.BorderColor(col.Alpha(0.3)), s.BorderWidth(0, 0, 1, 0)).Role(ui.RoleStatus).Label(message).Key("bar")
			kit.Arrive(bar, s.Transform{Y: -t.Space(12)}, 0).Style(collapse).Children(func() {
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(col))
				ui.Text(message).Style(s.Grow(1))
				if action != "" {
					act = button(action, true)
					kit.Click(act, sound.Tap, func() {
						kit.Log("Banner", "action")
					})
				}
				kit.Click(closer(o.Close), sound.Close, func() {
					open.Set(false)
					kit.Log("Banner", "closed")
				})
			})
		})
	})
	return root, act
}
