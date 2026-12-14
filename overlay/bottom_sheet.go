package overlay

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BottomSheetOptions 调整 BottomSheet。
type BottomSheetOptions struct {
	Heights []float32
}

// BottomSheet 是in-window panel dragged between snap heights, or down to。
// Close. It is the 桌面/库 path: same process, same window, theme and。
// Tester stay in one 视图。
//
// On 手机, prefer mygo.PresentSheet (a child *mygo.Window with 原生。
// 说明：detents). PresentSheet is window-level, not a ui.Element, so hosts that need。
// 说明：a system sheet open a window and call PresentSheet themselves; this package。
// 说明：does not wrap it。
func BottomSheet(title string, open *bool, snap *int, o BottomSheetOptions, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	hs := o.Heights
	if hs == nil {
		hs = []float32{t.Space(50), t.Space(100)}
	}
	if title == "" || open == nil || snap == nil || content == nil || !valid(*snap, len(hs)) {
		panic(fmt.Sprintf("overlay: BottomSheet %q needs open, a snap and content", title))
	}
	for i, h := range hs {
		if h <= 0 || math.IsInf(float64(h), 0) || math.IsNaN(float64(h)) || (i > 0 && h <= hs[i-1]) {
			panic(fmt.Sprintf("overlay: BottomSheet %q heights must be finite, positive and rising", title))
		}
	}
	top := hs[len(hs)-1]
	root := ui.Box()
	openSig := hostOpen(root, open)
	// 档位镜像成信号：直接 Watch 宿主的 *snap 就读不到任何信号——那是个普通整数，
	// Watch 登记那一趟跑完就再不复发，宿主在外面把档位改了，格子根本听不见。走 hostInt
	// 与 lightbox、step_dialog 同一口径：轮询把宿主的写接进来，信号变了再落回指针。
	snapSig := hostInt(root, snap)
	drag := ui.NewSignal(ui.Point{Y: top - hs[*snap]})
	ui.Watch(snapSig.Get, func(v, prev int) {
		// 门关着时也算「得归位」：宿主在门后换了档位，下次开门要停在新档上。
		if v != prev || !openSig.Peek() {
			drag.Set(ui.Point{Y: top - hs[v]})
		}
	})
	nearest := func(p ui.Point) ui.Point {
		best := top
		for _, h := range hs {
			if math.Abs(float64(top-h-p.Y)) < math.Abs(float64(best-p.Y)) {
				best = top - h
			}
		}
		return ui.Point{Y: best}
	}
	shut := func() {
		openSig.Set(false)
		root.SetChanged()
	}
	settle := func(to int) {
		*snap = to
		snapSig.Set(to)
		drag.Set(ui.Point{Y: top - hs[to]})
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("BottomSheet", "snapped", "index", to)
	}
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			back := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Justify(s.End)).Modal()
			back.OnShortcut(0, ui.KeyEscape, shut)
			kit.Arrive(back.Style(s.Background(kit.Shade(0.3))), s.Transform{}, 0)
			back.Children(func() {
				sheet := ui.Column().Style(s.Width(s.Fill), s.Height(top), s.Padding(theme.InsetSection.Pad()), s.Gap(t.Space(3)), s.Radius(t.Radius*2), s.Background(s.Palette.
					Background), s.Shadow(s.BoxShadow{X: 0, Y: -4, Blur: 24, Spread: 0, Color: kit.Shade(0.2)}), s.Y(func() float32 { return drag.Get().Y })).Role(ui.RoleDialog).Label(title)
				sheet.Draggable(drag, ui.DraggableOptions{
					Axis:      s.Vertical,
					Snap:      nearest,
					Animation: ui.Snappy,
					Bounds:    &ui.Rect{H: top},
					OnSettle: func(at ui.Point) {
						// 落回已经选中的那一档不再说一遍：OnSettle 每次到静止都会跑，
						// 而 settle 自己又把它送回原位，第二次到站只是同一个结果。
						if at.Y >= top {
							if openSig.Peek() {
								sound.Play(sound.Swipe)
								shut()
							}
							return
						}
						for i, h := range hs {
							if at.Y == top-h && i != *snap {
								settle(i)
							}
						}
					},
				})
				sheet.OnPressOutside(shut)
				kit.Arrive(sheet, s.Transform{Y: top}, 0).Children(func() {
					grip := kit.Press(ui.ButtonBase().Label(title).Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(t.Space(1))))
					grip.Children(func() {
						ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(1))).Style(s.Radius(999), s.Background(s.Palette.Border))
					})
					grip.OnShortcut(0, ui.KeyUp, func() {
						if *snap < len(hs)-1 {
							settle(*snap + 1)
						}
					})
					grip.OnShortcut(0, ui.KeyDown, func() {
						if *snap > 0 {
							settle(*snap - 1)
						}
					})
					ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
					content()
				})
			})
		})
	})
	moved(openSig, "BottomSheet", nil, nil)
	return root
}
