package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LootOptions word the chest; Count takes an item count.
type LootOptions struct{ Open, Count string }

// Loot is a chest that opens to items; cue Pop.
func Loot(items []Item, opened *bool, o LootOptions) ui.Element {
	c := ui.Current()
	def(&o.Open, "Open chest")
	if opened == nil || len(items) == 0 || len(items) > 8 {
		panic(fmt.Sprintf("game: Loot %q needs a state and 1 to 8 items", o.Open))
	}
	names := make([]string, len(items))
	for i, it := range items {
		validRarity("Loot", it.Name, it.Rarity)
		if it.Icon == "" || it.Count < 1 {
			panic(fmt.Sprintf("game: Loot %q needs an icon and a count of at least 1", it.Name))
		}
		names[i] = it.Name
	}
	unique("Loot", names)
	def(&o.Count, "× %d")
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	// 开没开由信号说了算：点击写信号，信号再回灌宿主的 *opened。
	op := ui.NewSignal(*opened)
	ui.Watch(op.Get, func(v, _ bool) { *opened = v })
	root.Children(func() {
		best := Common
		for _, it := range items {
			best = max(best, it.Rarity)
		}
		ink := rarityInk(t, best)
		ui.DynamicOn(op.Get, func(open bool) {
			chest := ui.Box().Style(s.Width(t.Space(20)), s.Height(t.Space(20))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius*1.5), s.Background(ink.Alpha(0.12)), s.TextColor(ink)).Key(open)
			if open {
				// 只淡入三成（起手还有七成不透明）：旧代码传的就是 Fade 0.3，满淡入会让开盒瞬间整块空掉。
				kit.ArriveFade(chest, s.Transform{Scale: 1.25, Rotate: -8}, 0.3, 0)
			}
			chest.Children(func() {
				mark := "package"
				if open {
					mark = "package-open"
				}
				glyph(mark, 40)
			})
			if !open {
				b := kit.Press(ui.ButtonBase().Label(o.Open).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)))
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
				b.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						glyph("key-round", 16)
						ui.Text(o.Open).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				})
				b.OnClick(func() {
					op.Set(true)
					sound.Play(sound.Pop)
					kit.Log("Loot", "opened", "items", len(items))
				})
				return
			}
			ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2)), s.Justify(s.Center)).Children(func() {
				for i, it := range items {
					tone := rarityInk(t, it.Rarity)
					cell := ui.Column().Style(s.Width(t.Space(20)), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(tone.Alpha(0.6)), s.Background(tone.Alpha(0.08))).Key(it.Name)
					kit.Arrive(cell, s.Transform{Y: -t.Space(10), Scale: 0.4}, 150*time.Millisecond+time.Duration(i)*110*time.Millisecond).
						Children(func() {
							glyph(it.Icon, 22).Style(s.TextColor(tone))
							ui.Text(it.Name).Style(s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center), s.SingleLine(true))
							if it.Count > 1 {
								kit.Muted(fmt.Sprintf(o.Count, it.Count)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.62)), s.NoShrink(true))
							}
						})
				}
			})
		})
	})
	return root
}
