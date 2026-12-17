package game

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Level 是一格关卡；Stars 取 0 到 3。
type Level struct {
	Name   string
	Stars  int
	Locked bool
}

// LevelPickOptions 给网格配文案；Label 与 Locked 取关卡名。
type LevelPickOptions struct {
	Title, Label, Locked, Total string
	Columns                     int
}

// LevelPick 是一片带星级的关卡网格；提示音是 Select。
func LevelPick(levels []Level, picked *int, o LevelPickOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Levels")
	if picked == nil || len(levels) == 0 || *picked < -1 || *picked >= len(levels) || o.Columns < 0 {
		panic(fmt.Sprintf("game: LevelPick %q needs levels and a pick in range", o.Title))
	}
	names := make([]string, len(levels))
	total := 0
	for i, l := range levels {
		if l.Stars < 0 || l.Stars > 3 || l.Locked && l.Stars > 0 {
			panic(fmt.Sprintf("game: LevelPick %q needs 0 to 3 stars, and none while locked", l.Name))
		}
		names[i] = l.Name
		total += l.Stars
	}
	unique("LevelPick", names)
	if *picked >= 0 && levels[*picked].Locked {
		panic(fmt.Sprintf("game: LevelPick %q pick %q is locked", o.Title, levels[*picked].Name))
	}
	def(&o.Label, "Level %s")
	def(&o.Locked, "Level %s, locked")
	def(&o.Total, "%d / %d")
	if o.Columns == 0 {
		o.Columns = 4
	}
	t := ui.Untrack(c.Theme)
	// 关卡格的亮态读这只信号：SetChanged 只触发 OnChange、不重建子树，
	// 装配轮算出的 on 会一直僵在初值，点了别的关卡也还亮着旧的那格。
	sel := ui.NewSignal(*picked)
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("map", o.Title, func() {
			ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				stars(1, t.Space(3), s.Palette.Warning)
				kit.Muted(fmt.Sprintf(o.Total, total, 3*len(levels))).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		ui.DynamicOn(sel.Get, func(cur int) {
			grid := ui.Box().Style(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)))
			grid.Children(func() {
				for i, l := range levels {
					on := cur == i
					label := fmt.Sprintf(o.Label, l.Name)
					if l.Locked {
						label = fmt.Sprintf(o.Locked, l.Name)
					}
					b := kit.Press(ui.ButtonBase().Label(label).Style(s.AspectRatio(1), s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1)), s.Radius(t.Radius*1.2)).
						Disabled(l.Locked).Checked(on)).Key(l.Name)
					bHot := kit.
						Hover(b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.SurfaceHover.Alpha(0.6).Mix(t.SurfaceHover, unit(bHot.Get())).
							Mix(s.Palette.Accent.Alpha(0.12), unit(on))
					}, ui.Snappy).Get))
					b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
					kit.Stagger(grid, b, i).Children(func() {
						if l.Locked {
							glyph("lock", 18).Style(s.TextColor(s.Palette.TextMuted))
							return
						}
						ui.Text(l.Name).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(t.Accent, unit(on))), s.MaxWidth(t.Space(16)), s.SingleLine(true))
						stars(l.Stars, t.Space(2.5), s.Palette.Warning)
					})
					b.OnClick(func() {
						// 按关卡名（不是建格时的下标）找现在的位子：按下之后关卡可能被重排过。
						at := slices.IndexFunc(levels, func(x Level) bool { return x.Name == l.Name })
						if at >= 0 && at != sel.Peek() && !levels[at].Locked {
							*picked = at
							sel.Set(at)
							sound.Play(sound.Select)
							kit.Log("LevelPick", "picked", "index", at)
						}
					})
				}
			})
		})
	})
	return root
}
