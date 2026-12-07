package marketing

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeroOptions word the hero; Eyebrow shows above the title.
type HeroOptions struct{ Eyebrow string }

// Hero is a headline with two actions; cue Tap.
func Hero(title, text, primary, secondary string, o HeroOptions) (root, first, second ui.Element) {
	c := ui.Current()
	if strings.TrimSpace(title) == "" || strings.TrimSpace(primary) == "" || strings.TrimSpace(secondary) == "" || primary == secondary {
		panic(fmt.Sprintf("marketing: Hero %q needs a title and two different actions", title))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(t.Background.Mix(t.Accent, 0.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(10), t.Space(6)), s.Align(s.Center), s.Background(t.Background.Mix(t.Accent, 0.05)))
	rise := func(e ui.Element, i int) ui.Element {
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		return kit.Arrive(e, s.Transform{Y: t.Space(4)}, time.Duration(i)*90*time.Millisecond)
	}
	root.Children(func() {
		if o.Eyebrow != "" {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			pill := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3)), s.Radius(999), s.Background(s.Palette.
				Accent.Alpha(0.12)), s.TextColor(s.Palette.
				Accent))
			rise(pill, 0).Children(func() {
				glyph("sparkles", 14)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(70)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Eyebrow).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(70)), s.SingleLine(true))
			})
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(1.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		rise(ui.Text(title).Style(s.FontSize(t.Rem(1.9)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center)), 1)
		if text != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(120)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			rise(kit.Muted(text).Style(s.FontSize(t.Rem(0.95)), s.Width(s.Fill), s.MaxWidth(t.Space(120)), s.TextAlign(s.Center), s.Wrap(true)), 2)
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("actions")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		rise(ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2)), s.Justify(s.Center), s.Padding(t.Space(2), 0, 0, 0)), 3).Children(func() {
			first = action(primary, "arrow-right", true, t.Space(60))
			second = action(secondary, "", false, t.Space(60))
		})
	})
	first.OnClick(func() {
		sound.Play(sound.Tap)
		kit.Log("Hero", "action", "primary", true)
	})
	second.OnClick(func() {
		sound.Play(sound.Tap)
		kit.Log("Hero", "action", "primary", false)
	})
	return root, first, second
}
