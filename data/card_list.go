package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card is a title, text and Lucide icon.
type Card struct{ Title, Text, Icon string }

// CardList stacks cards that lift on hover.
func CardList(label string, cards []Card, chosen *int) ui.Element {
	c := ui.Current()
	if label == "" || len(cards) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(cards) {
		panic(fmt.Sprintf("data: CardList %q needs cards and a choice or -1", label))
	}
	for _, card := range cards {
		if card.Title == "" {
			panic(fmt.Sprintf("data: CardList %q cards need titles", label))
		}
		icon.Must(card.Icon)
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleList).Label(label)
	shown := *chosen
	root.Children(func() {
		for i, card := range cards {
			b := kit.Press(ui.ButtonBase().Label(card.Title).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
				Background)).Checked(i == shown)).Key(i)
			bHot := kit.
				Hover(b)

			// The lift is handed to the paint as an animated value: a view is
			// made once, so a height read here would be the one it kept.
			b.Style(ui.LivePose(ui.AnimatedPose{Y: ui.AnimateTo(func() float32 { return -t.Space(1) * unit(bHot.Get()) }, ui.Snappy)})).Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)}), s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(i == shown)) }, ui.Snappy).Get))
			kit.Arrive(b, s.Transform{Y: t.Space(3)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12))).Children(func() {
					ui.Icon(icon.Must(card.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
				})
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
					ui.Text(card.Title).Style(s.FontWeight(s.Bold))
					if card.Text != "" {
						kit.Muted(card.Text)
					}
				})
			})
			b.OnClick(func() {
				*chosen = i
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("CardList", "chose", "index", i)
			})
		}
	})
	return root
}
