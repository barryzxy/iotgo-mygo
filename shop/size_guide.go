package shop

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SizeRow 是one size guide row。
type SizeRow struct {
	Size, Chest, Waist string
}

// SizeGuideOptions 文案化button and column heads。
type SizeGuideOptions struct{ Guide, Size, Chest, Waist string }

// SizeGuide opens a striped size table popover; cue Open.
func SizeGuide(rows []SizeRow, open *bool, o SizeGuideOptions) ui.Element {
	c := ui.Current()
	if len(rows) == 0 || open == nil {
		panic("shop: SizeGuide needs rows and open state")
	}
	for _, r := range rows {
		if r.Size == "" || r.Chest == "" || r.Waist == "" {
			panic(fmt.Sprintf("shop: SizeGuide row %q needs every cell", r.Size))
		}
	}
	def(&o.Guide, "Size guide")
	def(&o.Size, "Size")
	def(&o.Chest, "Chest")
	def(&o.Waist, "Waist")
	t := ui.Untrack(c.Theme)
	// 开合住信号并写回宿主 *open；外部（Esc/点击别处）关闭时补一声 Close。
	openSig := ptrBool(open)
	kit.TrackOpen(openSig)
	// 同 MiniCart：开合归宿主，比上一趟而不是比零值，免得整页重装配把「本来开着」听成
	// 刚关掉了一次。
	kit.WhenMoved(openSig.Get, func(v, _ bool) {
		if !v {
			sound.Play(sound.Close)
			kit.Log("SizeGuide", "dismissed")
		}
	})
	root := ui.Box().Style(s.AlignSelf(s.Start))
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(o.Guide).Style(s.Radius(999)).Expanded(openSig.Get))
		hov := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(hov.Get() || openSig.Get())) }, ui.Snappy).Get))
		b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(openSig.Get())) }, ui.Snappy).Get))
		b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3))).Children(func() {
				ui.Icon(icon.Must("ruler")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(o.Guide).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
			})
		})
		b.OnClick(func() {
			next := !openSig.Get()
			openSig.Set(next)
			if next {
				sound.Play(sound.Open)
			}
			kit.Log("SizeGuide", "toggled", "open", next)
		})
		ui.PopoverBase(b, openSig, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.Width(t.Space(72))).Style(s.Padding(t.Space(2))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95, Y: -t.Space(1)}, 0)
			cells := func(bg s.Color, bold bool, values ...string) ui.Element {
				return ui.Row().Style(s.Width(s.Fill), s.Radius(t.Space(1)), s.Background(bg)).Children(func() {
					for i, v := range values {
						cell := ui.Text(v).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(t.Space(1.5), t.Space(2))).Key(i)
						if bold {
							cell.Style(s.FontWeight(s.Bold)).Style(s.TextColor(s.Palette.TextMuted))
						}
					}
				})
			}
			cells(s.Palette.Surface, true, o.Size, o.Chest, o.Waist).Key("head")
			list := ui.ScrollView().Key("rows").Style(s.Width(s.Fill), s.MaxHeight(t.Space(64)))
			list.Children(func() {
				for i, r := range rows {
					kit.Stagger(list, cells(s.Palette.Surface.Alpha(0.5*unit(i%2 == 1)), false, r.Size, r.Chest, r.Waist), i).Key(i)
				}
			})
		})
	})
	return root
}
