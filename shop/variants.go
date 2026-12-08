package shop

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VariantStock is one variant, its stock and optional swatch.
type VariantStock struct {
	Name   string
	Stock  int
	Swatch style.Color
}

// VariantsOptions word the groups; Stock takes the count left.
type VariantsOptions struct{ Color, Size, Stock string }

// Variants picks a swatch and size, sold-out struck; cue Select.
func Variants(colors, sizes []VariantStock, color, size *int, o VariantsOptions) ui.Element {
	c := ui.Current()
	if len(colors) == 0 || len(sizes) == 0 || color == nil || size == nil ||
		*color < -1 || *color >= len(colors) || *size < -1 || *size >= len(sizes) {
		panic("shop: Variants needs options and selections or -1")
	}
	for _, list := range [][]VariantStock{colors, sizes} {
		seen := map[string]bool{}
		for _, v := range list {
			if v.Name == "" || seen[v.Name] || v.Stock < 0 {
				panic(fmt.Sprintf("shop: Variants needs unique named variants with stock, got %q", v.Name))
			}
			seen[v.Name] = true
		}
	}
	def(&o.Color, "Color")
	def(&o.Size, "Size")
	def(&o.Stock, "%d left")
	t := ui.Untrack(c.Theme)
	// 两组选择各住一个信号，写回宿主的 color/size；按钮高亮与页脚名称都跟着它反应。
	pick := [2]*ui.Signal[int]{ptrInt(color), ptrInt(size)}
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Role(ui.RoleGroup)
	root.Children(func() {
		for g, group := range []struct {
			name  string
			items []VariantStock
		}{{o.Color, colors}, {o.Size, sizes}} {
			groupSel := pick[g]
			name := ui.NewMemo(func() string {
				s := groupSel.Get()
				if s < 0 {
					return ""
				}
				return group.items[s].Name
			})
			left := ui.NewMemo(func() int {
				s := groupSel.Get()
				if s < 0 {
					return -1
				}
				return group.items[s].Stock
			})
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5))).Children(func() {
				ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
					ui.Text(group.name).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold))
					ui.Show(func() bool { return groupSel.Get() >= 0 }, func() {
						kit.Muted(name.Get).Style(style.FontSize(t.Rem(0.8))).ContentTransition(ui.ContentTransition{})
						// 库存吃紧的小药丸：出现/消失靠 ui.Show，计数文字靠 memo 反应式更新。
						ui.Show(func() bool { return left.Get() >= 0 && left.Get() < 5 }, func() {
							label := ui.NewMemo(func() string { return fmt.Sprintf(o.Stock, left.Get()) })
							ui.Row().Style(style.NoShrink(true), style.Padding(theme.InsetChip.Pad()), style.Radius(999), style.Background(style.Palette.Warning.Alpha(0.12))).Children(func() {
								ui.Text(label.Get).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Warning), style.NoShrink(true)).ContentTransition(ui.ContentTransition{})
							})
						})
					})
				})
				ui.Row().Style(style.Wrap(true), style.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Children(func() {
					for i, v := range group.items {
						on := func() bool { return groupSel.Get() == i }
						out := v.Stock == 0
						selName := fmt.Sprintf("%s (%s)", v.Name, fmt.Sprintf(o.Stock, v.Stock))
						swatch := v.Swatch.A > 0
						b := kit.Press(ui.ButtonBase().Label(selName).Tooltip(v.Name).Style(style.Radius(999)).Checked(on)).Key(v.Name).Disabled(out)
						if swatch {
							b.Style(style.Width(t.Space(9)), style.Height(t.Space(9))).Style(style.Padding(t.Space(0.75)))
						} else {
							b.Style(style.MinWidth(t.Space(11))).Style(style.Padding(t.Space(1.5), t.Space(3))).Style(style.Radius(t.Radius))
						}
						hover := wireHover(b)
						b.Style(style.BorderWidth(t.Space(0.5)), style.BorderColor(ui.AnimateColorTo(func() style.Color {
							return t.Border.Mix(t.Accent, unit(on())).Mix(t.TextMuted, 0.4*unit(hover.Get() && !on()))
						}, ui.Snappy).Get))
						b.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
							if !out {
								return
							}
							var slash ui.Path
							slash.MoveTo(r.X+r.W*0.2, r.Y+r.H*0.8).LineTo(r.X+r.W*0.8, r.Y+r.H*0.2)
							p.StrokePath(&slash, 1, style.Palette.TextMuted)
						}))
						b.Children(func() {
							// swatch/out 建件时即定，if 跑一次没问题。
							if swatch {
								ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(999), style.Background(v.Swatch))
								return
							}
							ui.Text(v.Name).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.NoShrink(true), style.TextAlign(style.Center))
						})
						b.OnClick(func() {
							if !out && !on() {
								groupSel.Set(i)
								sound.Play(sound.Select)
								kit.Log("Variants", "selected", "group", g, "index", i)
							}
						})
					}
				})
			}).Key(g)
		}
	})
	return root
}
