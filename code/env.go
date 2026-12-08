package code

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EnvVar is one environment variable.
type EnvVar struct {
	Key, Value string
}

// EnvOptions are the copy knobs of Env.
type EnvOptions struct {
	Show, Hide, Empty string
}

// mask hides a value without telling its length.
const mask = "••••••••"

// Env shows KEY=value rows, values masked until shown; cue Toggle.
func Env(label string, vars []EnvVar, shown *bool, o EnvOptions) ui.Element {
	c := ui.Current()
	if label == "" || shown == nil {
		panic(fmt.Sprintf("code: Env %q needs a label and a bound toggle", label))
	}
	seen := map[string]bool{}
	for _, v := range vars {
		if v.Key == "" || seen[v.Key] {
			panic(fmt.Sprintf("code: Env %q needs a unique key in every variable", label))
		}
		seen[v.Key] = true
	}
	def(&o.Show, "Show values")
	def(&o.Hide, "Hide values")
	def(&o.Empty, "No variables")
	t := ui.Untrack(c.Theme)
	// 显示与否归宿主（*shown），件读镜像信号；眼睛、值文本、锁图标都跟着它变。
	vis := live(func() bool { return *shown })
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	var toggle ui.Element
	root.Children(func() {
		kit.CardHead("key-round", label, func() {
			// 图标按钮的无障碍名与图形都读信号：1.0 的视图只装配一遍，
			// 写成静态字符串就永远停在装配时的那一句。
			name := func() string {
				if vis.Get() {
					return o.Hide
				}
				return o.Show
			}
			glyph := func() *ui.SVG {
				if vis.Get() {
					return icon.Must("eye-off")
				}
				return icon.Must("eye")
			}
			b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(7)), s.Height(t.Space(7)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
			toggle = b
			bHot := kit.Hover(b)
			// 底色是悬停灰与被显示时的一点强调色，两者都随信号动。
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.14), unit(vis.Get()))
			}, ui.Snappy).Get))
			b.Children(func() {
				ui.Icon(glyph).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0)).Children(func() {
			if len(vars) == 0 {
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)), s.Padding(t.Space(3)), s.AlignSelf(s.Center))
			}
			for i, v := range vars {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.25), t.Space(3)), s.BorderColor(s.Palette.
					Border.Alpha(unit(i < len(vars)-1))), s.BorderWidth(0, 0, 1, 0)).Key(v.Key)
				kit.Stagger(root, row, i).Children(func() {
					ui.Text(v.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
					kit.Muted("=").Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
					// 值与色调都随显示开关变，交给 s.Dynamic 每次重算，
					// ContentTransition 让明文与掩码之间做一次交叉淡入。
					value := func() string {
						if vis.Get() {
							return v.Value
						}
						return mask
					}
					ink := func() s.Attr {
						if vis.Get() {
							return s.TextColor(s.Palette.Text)
						}
						return s.TextColor(s.Palette.TextMuted)
					}
					ui.Text(value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Dynamic(ink), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).
						ContentTransition(ui.ContentTransition{})
					// 锁的淡入淡出挂在组件级动画值上，元素级 AnimateTo 已随 1.0 移除。
					k := ui.AnimateTo(func() float32 { return unit(!vis.Get()) }, ui.Snappy)
					ui.Icon(icon.Must("lock")).Style(s.Width(12), s.Height(12), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)).Style(ui.LiveOpacity(k))
				})
			}
		})
	})
	toggle.OnClick(func() {
		*shown = !*shown
		vis.Set(*shown)
		sound.Play(sound.Toggle)
		kit.Log("Env", "shown", "on", *shown)
	})
	return root
}
