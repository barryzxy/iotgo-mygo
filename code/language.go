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
	t := ui.Untrack(c.Theme)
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
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(3))).Children(func() {
			bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(2.5)), style.Radius(999), style.Background(style.Palette.Surface))
			// 条形从 0 长到满：关键帧在装配时造一次，画布读 Peek。
			grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{})
			// 值一动就请帧重画，否则画布只在别的原因重绘时才跟着动。
			ui.Effect(func() {
				grow.Get()
				bar.Repaint()
			})
			bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				x := r.X
				at := grow.Peek()
				for i, s := range shares {
					w := float32(s.Share) * at
					if seg := r.W*w - 2; seg > 0 {
						p.Fill(ui.Rect{X: x, Y: r.Y, W: seg, H: r.H}, inks[i], 0)
					}
					x += r.W * w
				}
			}))
			ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
				for i, s := range shares {
					pct := strconv.Itoa(int(s.Share*100+0.5)) + "%"
					item := ui.Row().Style(style.MinWidth(0), style.Gap(t.Space(2)), style.Align(style.Center)).Label(s.Name + " " + pct).Key(s.Name)

					kit.Stagger(root, item, i).Children(func() {
						ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5))).Style(style.NoShrink(true), style.Radius(999), style.Background(inks[i]))
						ui.Text(s.Name).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						kit.Numeric(pct).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.NoShrink(true))
					})
				}
			})
		})
	})
	return root
}
