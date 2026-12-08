package project

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RetroColumn is one retrospective column.
type RetroColumn struct {
	Title string
	Cards []string
}

// RetroOptions word the add button and a new card.
type RetroOptions struct{ Add, NewCard string }

// Retro shows went-well, improve, and actions columns; cue Pop.
func Retro(columns *[]RetroColumn, o RetroOptions) ui.Element {
	c := ui.Current()
	if columns == nil || len(*columns) == 0 {
		panic("project: Retro needs columns")
	}
	titles := make([]string, len(*columns))
	for i, column := range *columns {
		titles[i] = column.Title
		for _, text := range column.Cards {
			if text == "" {
				panic(fmt.Sprintf("project: Retro column %q has an empty card", column.Title))
			}
		}
	}
	unique("Retro", titles)
	def(&o.Add, "Add card")
	def(&o.NewCard, "New card")
	t := ui.Untrack(c.Theme)
	looks := []struct {
		glyph string
		ink   s.Color
	}{{"thumbs-up", s.Palette.Success}, {"wrench", s.Palette.Warning}, {"rocket", s.Palette.Accent}}
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Role(ui.RoleGroup)
	// 视图在 1.0 只装配一次，回调改的是宿主切片：列、计数与卡片都读这条版本号。
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	// 列按标题说话：按下之后、松手之前宿主可能换过顺序，按标题才找得到当场那一列。
	colAt := func(title string) int {
		return slices.IndexFunc(*columns, func(column RetroColumn) bool { return column.Title == title })
	}
	cardsOf := func(title string) []string {
		rev.Get()
		if i := colAt(title); i >= 0 {
			return (*columns)[i].Cards
		}
		return nil
	}
	root.Children(func() {
		ui.For(func() []string {
			rev.Get()
			out := make([]string, len(*columns))
			for i, column := range *columns {
				out[i] = column.Title
			}
			return out
		}, func(title string) string { return title }, func(title string) {
			i := colAt(title)
			if i < 0 {
				return
			}
			look := looks[i%len(looks)]
			zone := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(look.ink.Alpha(0.07)))
			kit.Arrive(zone, s.Transform{Y: t.Space(2)}, 0)

			zone.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(0, t.Space(0.5))).Children(func() {
					glyph(look.glyph, 14).Style(s.TextColor(look.ink))
					ui.Text(title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					kit.Chip(func() string { return fmt.Sprint(len(cardsOf(title))) }, look.ink)
				})
				cards := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				cards.Children(func() {
					// 卡片以列表里的位次为键：同名的两张卡片各是各的行，追加一张只添一行，
					// 整列不重建，列自己的进场也就不会重播。
					ui.For(func() []int {
						out := make([]int, len(cardsOf(title)))
						for k := range out {
							out[k] = k
						}
						return out
					}, func(k int) int { return k }, func(k int) {
						// 行体里读的是快照，不是依赖：这一行该由外层的 For 重做。
						list := ui.Untrack(func() []string { return cardsOf(title) })
						if k >= len(list) {
							return
						}
						note := ui.Text(list[k]).Style(s.FontSize(t.Rem(0.78)), s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
							Background), s.BorderWidth(1), s.BorderColor(s.Palette.
							Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: kit.Shade(0.05)}))
						kit.Stagger(cards, note, k)
					})
				})
				add := kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5)), s.Radius(t.Radius)))
				addHot := kit.
					Hover(add)

				add.Style(s.Background(ui.AnimateColorTo(func() s.Color { return look.ink.Alpha(0).Mix(look.ink.Alpha(0.12), unit(addHot.Get())) }, ui.Snappy).Get))
				add.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(look.ink, unit(addHot.Get())) }, ui.Snappy).Get))
				add.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						glyph("plus", 14)
						ui.Text(o.Add).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					})
				})
				add.OnClick(func() {
					j := colAt(title)
					if j < 0 {
						return
					}
					(*columns)[j].Cards = append((*columns)[j].Cards, o.NewCard)
					bump()
					sound.Play(sound.Pop)
					kit.Log("Retro", "added", "column", title, "cards", len((*columns)[j].Cards))
				})
			})
		})
	})
	return root
}
