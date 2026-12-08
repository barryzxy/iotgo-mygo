package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SharedMoveOptions tune a SharedMove.
type SharedMoveOptions struct {
	Back string
}

// shared is one SharedMove item's flight identity.
type shared struct {
	root uint64
	i    int
}

// SharedMove flies a list item into its detail and back.
func SharedMove(items []string, open *ui.Signal[int], detail func(i int), o SharedMoveOptions) ui.Element {
	if len(items) == 0 || open == nil || detail == nil {
		panic("motion: SharedMove needs items, an open signal and a detail")
	}
	if v := open.Peek(); v < -1 || v >= len(items) {
		panic("motion: SharedMove needs an open index from -1")
	}
	for _, item := range items {
		if item == "" {
			panic("motion: SharedMove items need text")
		}
	}
	if o.Back == "" {
		o.Back = "Back"
	}
	t := ui.Untrack(ui.Current().Theme)
	root := ui.Column().Style(s.Gap(t.Space(2)))
	id := root.ID()
	fly := func(i int) s.Attr {
		return ui.Animate(&ui.Transition{Animation: ui.Snappy, Fly: true, Position: true, Size: true, Colors: true, Shadow: true, Match: shared{id, i}})
	}
	return root.Children(func() {
		// 列表与详情都按 open 的值重建：换一项才拿得到新下标，而不是建件那刻定死。
		ui.DynamicOn(open.Get, func(i int) {
			if i < 0 {
				for n, label := range items {
					idx := n
					text := label
					row := ui.ButtonBase().Label(text).Style(s.Padding(t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Background(s.Palette.Surface)).Key(idx)
					kit.Press(row).Children(func() {
						ui.Text(text).Label(text).Style(fly(idx))
					})
					kit.Click(row, sound.Open, func() {
						open.Set(idx)
						kit.Log("SharedMove", "opened", "index", idx)
					})
				}
				return
			}
			text := items[i]
			kit.Card().Key("detail").Style(s.Padding(t.Space(4)), s.Gap(t.Space(3)), s.Align(s.Start)).Children(func() {
				ui.Text(text).Label(text).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.25)), fly(i))
				detail(i)
				back := ui.Button(o.Back).Label(o.Back)
				kit.Click(back, sound.Close, func() {
					open.Set(-1)
					kit.Log("SharedMove", "closed", "index", i)
				})
			})
		})
	})
}
