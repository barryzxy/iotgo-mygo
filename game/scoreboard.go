package game

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Team is one side of a scoreboard.
type Team struct {
	Name  string
	Score int
}

// ScoreboardOptions word the board; Add takes a team name.
type ScoreboardOptions struct{ Period, Add, Point string }

// Scoreboard shows two scores that roll and bump; cue Pop.
func Scoreboard(teams *[2]Team, o ScoreboardOptions) ui.Element {
	c := ui.Current()
	if teams == nil {
		panic("game: Scoreboard needs two teams")
	}
	for _, tm := range teams {
		if strings.TrimSpace(tm.Name) == "" || tm.Score < 0 {
			panic(fmt.Sprintf("game: Scoreboard team %q needs a name and a score of at least 0", tm.Name))
		}
	}
	if teams[0].Name == teams[1].Name {
		panic(fmt.Sprintf("game: Scoreboard has two teams named %q", teams[0].Name))
	}
	def(&o.Add, "Add a point to %s")
	def(&o.Point, "+1")
	t := ui.Untrack(c.Theme)
	root := card().Style(style.Direction(style.Horizontal), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(5), t.Space(4))).Role(ui.RoleGroup)
	// 两边分数与「刚加的一分」都住进信号：数字、领先色、按钮禁用都跟着它们。
	score := ui.NewSignal([2]int{teams[0].Score, teams[1].Score})
	bump := [2]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false)}
	root.Children(func() {
		side := func(i int) {
			tm := teams[i]
			lead := func() bool {
				q := score.Get()
				return q[i] > q[1-i]
			}
			full := func() bool { return score.Get()[i] == math.MaxInt }
			fresh := func() bool { return bump[i].Get() }
			// 刚加的一分撑大再落回：短生布尔信号，120 毫秒后自己关掉。
			ui.Effect(func() {
				if !fresh() {
					return
				}
				ui.OnCleanup(c.After(120*time.Millisecond, func() { bump[i].Set(false) }))
			})
			pop := ui.AnimateTo(func() float32 {
				if fresh() {
					return 1.25
				}
				return 1
			}, ui.Bouncy)
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				display.Avatar(tm.Name, nil).Style(style.Width(t.Space(10)), style.Height(t.Space(10)))
				ui.Text(tm.Name).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.MaxWidth(t.Space(36)), style.SingleLine(true))
				n := kit.Numeric(func() string { return fmt.Sprint(score.Get()[i]) }).Style(style.FontSize(t.Rem(2.6)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.TextAlign(style.Center), style.SingleLine(true))
				n.Style(style.ScaleX(pop.Get), style.ScaleY(pop.Get))
				n.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(t.Accent, unit(lead())) }, ui.Snappy).Get))
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Add, tm.Name)).Style(style.Padding(t.Space(1), t.Space(3.5)), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border), style.NoShrink(true)).Disabled(full))
				bHot := kit.
					Hover(b)

				b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
				b.Children(func() {
					ui.Text(o.Point).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.NoShrink(true))
				})
				b.OnClick(func() {
					q := score.Peek()
					if q[i] == math.MaxInt {
						return
					}
					q[i]++
					teams[i].Score = q[i]
					score.Set(q)
					bump[i].Set(true)
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("Scoreboard", "scored", "side", i, "score", q[i])
				})
			}).Key(tm.Name)
		}
		side(0)
		ui.Column().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(0.75))).Style(style.Radius(999), style.Background(style.Palette.TextMuted))
			if o.Period != "" {
				kit.Chip(o.Period, style.Palette.Accent)
			}
		})
		side(1)
	})
	return root
}
