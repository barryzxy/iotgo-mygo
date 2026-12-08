package marketing

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Platform is one download target.
type Platform struct{ Name, Icon, Note, URL string }

// DownloadOptions word it; Get takes a platform, Opened each URL.
type DownloadOptions struct {
	Title, Text, Get string
	Opened           *string
}

// Download offers the app per platform; cue Tap.
func Download(platforms []Platform, o DownloadOptions) ui.Element {
	c := ui.Current()
	def(&o.Get, "Download for %s")
	if len(platforms) == 0 {
		panic(fmt.Sprintf("marketing: Download %q needs platforms", o.Title))
	}
	names := make([]string, len(platforms))
	for i, p := range platforms {
		if strings.TrimSpace(p.Icon) == "" || strings.TrimSpace(p.URL) == "" {
			panic(fmt.Sprintf("marketing: Download %q platform %q needs an icon and a URL", o.Title, p.Name))
		}
		names[i] = p.Name
	}
	unique("Download", names)
	t := c.Theme()
	var opened *ui.Signal[string]
	if o.Opened != nil {
		opened = ptrString(o.Opened)
	}
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		grid := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3))).Key("grid")
		grid.Children(func() {
			for i, p := range platforms {
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Get, p.Name)).Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Grow(1), s.Basis(t.Space(52)), s.MinWidth(0), s.Gap(t.Space(2)), s.Padding(t.Space(4)), s.Radius(t.Radius*1.5))).Key(strconv.Quote(p.Name))
				bHot := kit.
					Hover(b)

				hover := ui.AnimateTo(func() float32 { return unit(bHot.Get()) }, ui.Snappy)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.Accent, 0.04*hover.Get()) }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, hover.Get()) }, ui.Snappy).Get))
				kit.Stagger(grid, b, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						tile(p.Icon, s.Palette.Accent, t.Space(10))
						glyph("download", 18).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, hover.Get()) }, ui.Snappy).Get)).Style(ui.LivePose(func() s.Transform { return s.Transform{Y: t.Space(0.75) * hover.Get()} }))
					})
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					if p.Note != "" {
						kit.Muted(p.Note).Style(s.FontSize(t.Rem(0.74)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					}
				})
				b.OnClick(func() {
					c.OpenURL(p.URL)
					if opened != nil {
						opened.Set(p.URL)
					}
					sound.Play(sound.Tap)
					kit.Log("Download", "opened", "index", i)
				})
			}
		})
	})
	return root
}
