package marketing

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Logo is a customer mark: an icon and a wordmark.
type Logo struct{ Name, Icon string }

// LogoCloudOptions word the row.
type LogoCloudOptions struct{ Title string }

// LogoCloud scrolls customer logos in a loop; hover pauses it.
func LogoCloud(logos []Logo, o LogoCloudOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Trusted by teams at")
	if len(logos) < 2 {
		panic(fmt.Sprintf("marketing: LogoCloud %q needs two logos or more", o.Title))
	}
	names := make([]string, len(logos))
	for i, l := range logos {
		if l.Icon == "" {
			panic(fmt.Sprintf("marketing: LogoCloud logo %q needs an icon", l.Name))
		}
		names[i] = l.Name
	}
	unique("LogoCloud", names)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(4), 0)).Role(ui.RoleGroup).Label(o.Title)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.76)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
		motion.Marquee(motion.MarqueeOptions{}, func() {
			// TODO(mygo 1.0): .Gap(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(8)), s.Align(s.Center), s.Padding(0, t.Space(4)), s.TextColor(s.Palette.TextMuted)).Children(func() {
				for _, l := range logos {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						glyph(l.Icon, 20)
						// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(l.Name).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				}
			})
		}).Style(s.Width(s.Fill))
	})
	return root
}
