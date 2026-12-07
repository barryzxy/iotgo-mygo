package code

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LangShare is one language's share of a codebase.
type LangShare struct {
	Name  string
	Share float64
}

// Language is a bar of language shares whose segments grow.
func Language(label string, shares []LangShare) ui.Element {
	c := ui.Current()
	if label == "" || len(shares) == 0 {
		panic(fmt.Sprintf("code: Language %q needs a label and shares", label))
	}
	total := 0.0
	seen := map[string]bool{}
	for _, s := range shares {
		if s.Name == "" || seen[s.Name] || !(s.Share > 0 && s.Share <= 1) {
			panic(fmt.Sprintf("code: Language %q needs unique names and shares in (0,1]", label))
		}
		seen[s.Name] = true
		total += s.Share
	}
	if total > 1.0001 {
		panic(fmt.Sprintf("code: Language %q shares add to %v, over 1", label, total))
	}
	t := c.Theme()
	spare := []style.Color{style.Palette.Accent, style.Palette.Success, style.Palette.Warning, style.Palette.Danger, style.Palette.TextMuted}
	inks := make([]style.Color, len(shares))
	for i, s := range shares {
		ink, known := langInk(t, s.Name)
		if !known {
			ink = spare[i%len(spare)]
		}
		inks[i] = ink
	}
	root := kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		kit.CardHead("code", label, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Height(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(2.5)), style.Radius(999), style.Background(style.Palette.Surface))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			g := bar.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			widths := make([]float32, len(shares))
			for i, s := range shares {
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				widths[i] = bar.AnimateTo(fmt.Sprint("seg.", i), float32(s.Share), ui.Smooth) * g
			}
			bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				x := r.X
				for i, w := range widths {
					if seg := r.W*w - 2; seg > 0 {
						p.Fill(ui.Rect{X: x, Y: r.Y, W: seg, H: r.H}, inks[i], 0)
					}
					x += r.W * w
				}
			}))
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
				for i, s := range shares {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(s.Name)
					pct := strconv.Itoa(int(s.Share*100+0.5)) + "%"
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					item := ui.Row().Style(style.MinWidth(0), style.Gap(t.Space(2)), style.Align(style.Center)).Label(s.Name + " " + pct)
					kit.Stagger(root, item, i).Children(func() {
						// TODO(mygo 1.0): .Background(inks[i]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5))).Style(style.NoShrink(true), style.Radius(999), style.Background(inks[i]))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(s.Name).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(pct).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.NoShrink(true))
					})
				}
			})
		})
	})
	return root
}
