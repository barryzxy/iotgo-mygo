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
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(10), t.Space(6)), s.Align(s.Center), s.Background(t.Background.Mix(t.Accent, 0.05)))
	rise := func(e ui.Element, i int) ui.Element {
		return kit.Arrive(e, s.Transform{Y: t.Space(4)}, time.Duration(i)*90*time.Millisecond)
	}
	root.Children(func() {
		if o.Eyebrow != "" {
			pill := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3)), s.Radius(999), s.Background(s.Palette.
				Accent.Alpha(0.12)), s.TextColor(s.Palette.
				Accent))
			rise(pill, 0).Children(func() {
				glyph("sparkles", 14)
				ui.Text(o.Eyebrow).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(70)), s.SingleLine(true))
			})
		}
		rise(ui.Text(title).Style(s.FontSize(t.Rem(1.9)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center)), 1)
		if text != "" {
			rise(kit.Muted(text).Style(s.FontSize(t.Rem(0.95)), s.Width(s.Fill), s.MaxWidth(t.Space(120)), s.TextAlign(s.Center), s.Wrap(true)), 2)
		}

		rise(ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2)), s.Justify(s.Center), s.Padding(t.Space(2), 0, 0, 0)), 3).Children(func() {
			first = action(primary, "arrow-right", true, t.Space(60))
			second = action(secondary, "", false, t.Space(60))
		}).Key("actions")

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
