package code

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LineHighlight shows numbered code with marked lines that pulse once.
func LineHighlight(lang, code string, marked []int) ui.Element {
	c := ui.Current()
	if code == "" {
		panic("code: LineHighlight needs code")
	}
	n := len(linesOf(code))
	seen := map[int]bool{}
	for _, m := range marked {
		if m < 1 || m > n || seen[m] {
			panic(fmt.Sprintf("code: LineHighlight marks must be unique lines from 1 to %d", n))
		}
		seen[m] = true
	}
	order := slices.Sorted(slices.Values(marked))
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Role(ui.RoleGroup).Label(lang)
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		codeBody(lang, code, true, func(i int, row ui.Element) {
			if !seen[i+1] {
				return
			}
			k := slices.Index(order, i+1)
			// 脉冲是一次性的关键帧动画，装配时造好；画布读 Peek，值一动就请帧重画。
			pulse := ui.Keyframes([]ui.Keyframe{{Value: 1}, {At: 900 * time.Millisecond, Value: 0, Ease: ui.EaseOut}},
				ui.KeyframeOptions{Delay: time.Duration(k) * 90 * time.Millisecond})
			ui.Effect(func() {
				pulse.Get()
				row.Repaint()
			})
			row.Style(s.Background(s.Palette.Warning.Alpha(0.12))).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, s.Palette.Warning.Alpha(0.3*pulse.Peek()), 0)
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 3, H: r.H}, s.Palette.Warning, 0)
			})
		}, nil)
	})
}
