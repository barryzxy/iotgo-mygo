package content

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LinkCardOptions dress the card; Host defaults to the URL's.
type LinkCardOptions struct{ Icon, Host string }

// LinkCard is a titled link with a description; cue Tap.
func LinkCard(title, text, link string, o LinkCardOptions) ui.Element {
	c := ui.Current()
	def(&o.Icon, "link")
	u, err := url.Parse(link)
	if strings.TrimSpace(title) == "" || err != nil || u.Scheme == "" {
		panic(fmt.Sprintf("content: LinkCard %q needs a title and an absolute url: %v", title, err))
	}
	def(&o.Host, u.Host)
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Shadow(s.Palette.Text.Alpha(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(title).Role(ui.RoleLink).Style(s.Width(s.Fill), s.Padding(t.Space(4)), s.Radius(t.Radius*1.5), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: s.Palette.Text.Alpha(0.06)})))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(b, s.Transform{Y: t.Space(2)}, 0)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hover := unit(b.Hovered())
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, 0.5*hover) }, ui.Snappy).Get))
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, hover) }, ui.Snappy).Get))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	shift := b.AnimateTo("nudge", hover, ui.Snappy)
	b.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Start)).Children(func() {
			tile(o.Icon, s.Palette.Accent, t.Space(9))
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill))
				if text != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(text).Style(s.FontSize(t.Rem(0.8)), s.LineHeight(1.5), s.Width(s.Fill), s.Wrap(true))
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Host).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			})
			// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.Accent, hover)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			glyph("arrow-up-right", 16).Style(s.TextColor(t.TextMuted.Mix(t.Accent, hover))).Translate(t.Space(0.75)*shift, -t.Space(0.75)*shift)
		})
	})
	b.OnClick(func() {
		c.OpenURL(link)
		sound.Play(sound.Tap)
		kit.Log("LinkCard", "opened")
	})
	return b
}
