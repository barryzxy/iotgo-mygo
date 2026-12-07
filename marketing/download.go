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
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("grid")
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)))
		grid.Children(func() {
			for i, p := range platforms {
				c.Key(strconv.Quote(p.Name))
				// TODO(mygo 1.0): .Basis(t.Space(52)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Get, p.Name)).Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Grow(1), s.Basis(t.Space(52)), s.MinWidth(0), s.Gap(t.Space(2)), s.Padding(t.Space(4)), s.Radius(t.Radius*1.5)))
				hover := b.AnimateTo("hover", unit(b.Hovered()), ui.Snappy)
				b.Background(t.Background.Mix(t.Accent, 0.04*hover)).Border(1, t.Border.Mix(t.Accent, hover))
				kit.Stagger(grid, b, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						tile(p.Icon, s.Palette.Accent, t.Space(10))
						// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.Accent, hover)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
						glyph("download", 18).Style(s.TextColor(t.TextMuted.Mix(t.Accent, hover))).Translate(0, t.Space(0.75)*hover)
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					if p.Note != "" {
						kit.Muted(p.Note).FontSize(t.Rem(0.74)).FillWidth().MinWidth(0).SingleLine()
					}
				})
				if b.Clicked() {
					c.OpenURL(p.URL)
					if o.Opened != nil {
						*o.Opened = p.URL
					}
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("Download", "opened", "index", i)
				}
			}
		})
	})
	return root
}
