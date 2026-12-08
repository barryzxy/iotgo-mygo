package motion

import (
	"math/rand/v2"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShuffleOptions tune a Shuffle.
type ShuffleOptions struct {
	Label string
}

// Shuffle slides items to a new order on its button.
func Shuffle(items []string, o ShuffleOptions) ui.Element {
	unique("Shuffle", items)
	if o.Label == "" {
		o.Label = "Shuffle"
	}
	t := ui.Untrack(ui.Current().Theme)
	root := ui.Column().Style(s.Gap(t.Space(3)), s.Align(s.Start))
	order := ui.NewSignalFunc(identity(len(items)), slices.Equal)
	slide := shuffleSlide
	return root.Children(func() {
		kit.Click(ui.Button(o.Label), sound.Swipe, func() {
			next := rand.Perm(len(items))
			if slices.Equal(next, order.Peek()) {
				next = append(next[1:], next[0])
			}
			order.Set(next)
			kit.Log("Shuffle", "shuffled", "count", len(items))
		})
		// 行的身份认下标：次序一变，For 就带着原来的行滑过去，而不是整列重建。
		ui.Column().Style(s.Gap(t.Space(1.5))).Children(func() {
			ui.For(order, func(i int) int { return i }, func(i int) {
				ui.Box().Style(s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), slide).
					Children(func() { ui.Text(items[i]) })
			})
		})
	})
}
