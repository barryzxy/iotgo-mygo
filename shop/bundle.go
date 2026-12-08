package shop

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BundleOptions word the total; Off is saved from two items.
type BundleOptions struct {
	Title, Total, Save string
	Off                float64
}

// Bundle picks items for a bundle price; cue Toggle.
func Bundle(items []Product, selected *[]bool, currency string, o BundleOptions) ui.Element {
	c := ui.Current()
	if len(items) == 0 || selected == nil || len(*selected) != len(items) || currency == "" || !(o.Off >= 0 && o.Off < 1) {
		panic(fmt.Sprintf("shop: Bundle needs items, one flag each, a currency and Off in [0,1), got %v", o.Off))
	}
	for i, p := range items {
		validProduct("Bundle", p)
		if slices.IndexFunc(items, func(q Product) bool { return q.Name == p.Name }) != i {
			panic(fmt.Sprintf("shop: Bundle product %q must be unique", p.Name))
		}
	}
	def(&o.Title, "Frequently bought together")
	def(&o.Total, "Bundle price")
	def(&o.Save, "Save %s")
	// 勾选态放信号：切片不可比较，用 NewSignalFunc + slices.Equal，写前先克隆。
	sel := ptrBoolSlice(selected)
	// 总价与件数是勾选的派生值，做成 memo 让页脚跟着变。
	sum := ui.NewMemoFunc(func() float64 {
		v := 0.0
		for i, p := range items {
			if sel.Get()[i] {
				v += p.Price
			}
		}
		return v
	}, func(a, b float64) bool { return a == b })
	nSel := ui.NewMemo(func() int {
		n := 0
		for _, on := range sel.Get() {
			if on {
				n++
			}
		}
		return n
	})
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Text(o.Title).Style(s.FontWeight(s.Bold))
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// 缩略图行按 name 定 key：ui.For 让未变行原位保留，勾选取缩略图自己的信号。
			ui.For(items, func(p Product) string { return p.Name }, func(p Product) {
				i := slices.IndexFunc(items, func(q Product) bool { return q.Name == p.Name })
				if i > 0 {
					ui.Icon(icon.Must("plus")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
				}
				dim := ui.NewMemoFunc(func() float32 { return 0.35 + 0.65*unit(sel.Get()[i]) }, func(a, b float32) bool { return a == b })
				img := thumb(p.Image, t.Space(14))
				img.Style(s.Opacity(func() float32 { return dim.Get() }), ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Snappy}))
			})
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)))
		list.Children(func() {
			for i, p := range items {
				on := ui.NewMemoFunc(func() bool { return sel.Get()[i] }, func(a, b bool) bool { return a == b })
				// 勾选行按 name 定 key：宿主重排 items 时 keyed 行随数据滑动，被按的那块不会把
				// 点击错交给滑进指针的另一块（Bundle 的身份保持靠这条 key）。
				b := kit.Press(ui.ButtonBase().Label(p.Name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(p.Name)
				// 悬停底色走 s.Hover，勾选态由 Checked(on) 驱动，两者都不再逐帧轮询。
				b.Style(s.Hover(s.Background(s.Palette.SurfaceHover)), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
				kit.Stagger(list, b, i).Children(func() {
					checkbox(on.Get)
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					money(p.Price, currency).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
				})
				b.OnClick(func() {
					next := slices.Clone(sel.Get())
					next[i] = !next[i]
					sel.Set(next)
					sound.Play(sound.Toggle)
					kit.Log("Bundle", "toggled", "index", i, "selected", next[i])
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), 0, 0, 0), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Text(o.Total).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
			// 满两件才打折；金额随勾选滚动。
			ui.Show(func() bool { return nSel.Get() >= 2 }, func() {
				off := ui.NewMemoFunc(func() float64 {
					if nSel.Get() >= 2 {
						return o.Off
					}
					return 0
				}, func(a, b float64) bool { return a == b })
				// 省下的金额也随勾选变：Chip 收绑定，换数时原地换字。
				saved := ui.NewMemoFunc(func() string { return fmt.Sprintf(o.Save, moneyText(sum.Get()*off.Get(), currency)) }, func(a, b string) bool { return a == b })
				kit.Chip(saved, s.Palette.Success)
				moneyLive(sum, currency).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted), s.Strikethrough(true), s.NoShrink(true))
				discounted := ui.NewMemoFunc(func() float64 { return sum.Get() * (1 - off.Get()) }, func(a, b float64) bool { return a == b })
				moneyLive(discounted, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.05)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
			ui.Show(func() bool { return nSel.Get() < 2 }, func() {
				moneyLive(sum, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.05)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
	})
	return root
}
