package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TourStep 是one stop of a Tour。
type TourStep struct{ Title, Text string }

// TourOptions 调整 Tour。
type TourOptions struct {
	Back, Next, Done string
}

// 说明：Tour spotlights anchors in turn, a card under each。
func Tour(label string, anchors []ui.Element, steps []TourStep, step *int, open *bool, o TourOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(steps) == 0 || len(anchors) != len(steps) || step == nil || open == nil || !valid(*step, len(steps)) {
		panic(fmt.Sprintf("overlay: Tour %q needs an anchor per step, a step and open", label))
	}
	for _, s := range steps {
		if s.Title == "" {
			panic(fmt.Sprintf("overlay: Tour %q steps need titles", label))
		}
	}
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Done, "Done")
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	openSig := hostOpen(root, open)
	// 走到第几步也镜像成信号：洞的位置由 AnimateTo 跟着锚点走，它要能被「步数变了」
	// 唤醒；直接读宿主的 *step，那个普通变量改了没人通知，动画就不会起身。
	stepSig := hostInt(root, step)
	last := len(steps) - 1
	move := func(to int) {
		stepSig.Set(to)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Tour", "step", "index", to)
	}
	shut := func() {
		*open = false
		openSig.Set(false)
		root.SetChanged()
	}
	ui.Show(openSig, func() {
		pad := t.Space(2)
		target := func() ui.Element { return anchors[stepSig.Get()] }
		bounds := func() ui.Rect { return target().Bounds() }
		// 这一眼要的只是开门那一刻的摆位，所以明说「就读一次」：下面那四个 AnimateTo
		// 各自把 bounds 包在绑定里，那才是会跟着步数动的读数。
		r := ui.Untrack(bounds)
		used := []float32{r.X, r.Y, r.W, r.H}
		x := ui.AnimateTo(func() float32 { return bounds().X - pad }, ui.Snappy)
		y := ui.AnimateTo(func() float32 { return bounds().Y - pad }, ui.Snappy)
		w := ui.AnimateTo(func() float32 { return bounds().W + 2*pad }, ui.Snappy)
		h := ui.AnimateTo(func() float32 { return bounds().H + 2*pad }, ui.Snappy)
		ui.Overlay(func() {
			scrim := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0)).Modal().Role(ui.RoleDialog).Label(label)
			dim := kit.Shade(0.5)
			// 说明：A Draw function is handed a painter and runs on its own, so the four。
			// 说明：animated numbers are peeked there and the scrim is asked to repaint。
			// 每当 one of them 移动。
			ui.Effect(func() {
				_, _, _, _ = x.Get(), y.Get(), w.Get(), h.Get()
				scrim.Repaint()
			})
			scrim.Draw(func(p *ui.Painter, b ui.Rect) {
				xv, yv, wv, hv := x.Peek(), y.Peek(), w.Peek(), h.Peek()
				p.Fill(ui.Rect{X: b.X, Y: b.Y, W: b.W, H: yv - b.Y}, dim, 0)
				p.Fill(ui.Rect{X: b.X, Y: yv + hv, W: b.W, H: b.Y + b.H - yv - hv}, dim, 0)
				p.Fill(ui.Rect{X: b.X, Y: yv, W: xv - b.X, H: hv}, dim, 0)
				p.Fill(ui.Rect{X: xv + wv, Y: yv, W: b.X + b.W - xv - wv, H: hv}, dim, 0)
			})
			kit.Settle(scrim, used, func() []float32 {
				b := bounds()
				return []float32{b.X, b.Y, b.W, b.H}
			})
			hole := ui.Box().Style(style.Position(style.Absolute), style.Left(func() float32 { return x.Get() }), style.Top(func() float32 { return y.Get() }), style.Width(func() float32 { return w.Get() }), style.Height(func() float32 { return h.Get() }))
			kit.Arrive(scrim, style.Transform{}, 0).Children(func() {
				ui.AttachTo(hole, ui.Placement{Side: ui.SideBottom, Offset: t.Space(3)}, func(ui.Element) {
					// 卡片的字与按钮按步数取，所以它得随步数重建；key 换成新的一步，
					// 旧卡才走退场、新卡才播入场，而不是同一张卡就地改字。
					ui.DynamicOn(stepSig.Get, func(shown int) {
						card := ui.Column().Style(style.Margin(t.Space(3), 0, 0, 0), style.Width(t.Space(72)), style.Padding(theme.InsetCard.Pad()), style.Gap(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.
							Background), style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.2)})).Key(shown)
						kit.Arrive(card, style.Transform{Y: t.Space(2)}, 0).Children(func() {
							kit.Muted(fmt.Sprintf("%d / %d", shown+1, len(steps))).Style(style.FontSize(t.Rem(0.8)))
							ui.Text(steps[shown].Title).Style(style.FontWeight(style.Bold))
							kit.Muted(steps[shown].Text)
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Justify(style.End)).Children(func() {
								quiet(o.Back).Disabled(shown == 0).OnClick(func() {
									move(shown - 1)
								})
								if shown < last {
									primary(o.Next, style.Palette.Accent, style.Palette.AccentText).OnClick(func() {
										move(shown + 1)
									})
									return
								}
								primary(o.Done, style.Palette.Accent, style.Palette.AccentText).OnClick(func() {
									sound.Play(sound.Tick)
									shut()
								})
							})
						})
					})
				})
			})
			// Escape 落在挡住整屏的背板上，而它不收键盘焦点：要用 OverlayShortcut，
			// OnShortcut 只送给拿着焦点的元素。
			scrim.OverlayShortcut(0, ui.KeyEscape, func() {
				shut()
			})
		})
	})
	moved(openSig, "Tour", nil, nil)
	return root
}
