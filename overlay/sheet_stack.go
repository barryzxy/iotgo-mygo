package overlay

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SheetStackOptions tune a SheetStack.
type SheetStackOptions struct {
	Close string
}

// SheetStack stacks depth sheets, lower ones scaled back.
func SheetStack(titles []string, depth *int, page func(i int), o SheetStackOptions) ui.Element {
	if len(titles) == 0 || depth == nil || page == nil || *depth < 0 || *depth > len(titles) {
		panic("overlay: SheetStack needs titles, a depth 0..len(titles) and a page")
	}
	for _, s := range titles {
		if s == "" {
			panic("overlay: SheetStack titles need text")
		}
	}
	def(&o.Close, "Close")
	t := ui.Untrack(ui.Current().Theme)
	root := ui.Box()
	depthSig := hostInt(root, depth)
	pop := func() {
		depthSig.Set(max(0, depthSig.Peek()-1))
		root.SetChanged()
	}
	sheetExit := style.Of(
		style.Exit(style.Translate(0, t.Space(100))),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond}, Pose: true}),
	)
	ui.Show(func() bool { return depthSig.Get() > 0 }, func() {
		ui.Overlay(func() {
			// 叠层上的 Escape 走 OverlayShortcut 而不是 OnShortcut：后者只送给拿
			// 着键盘焦点的元素，而挡住整屏的背板自己不收焦点，Escape 就落空了。
			back := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0)).Modal()
			back.OverlayShortcut(0, ui.KeyEscape, pop)
			kit.Arrive(back.Style(style.Background(kit.Shade(0.3))), style.Transform{}, 0)
			back.Children(func() {
				// The stack lists the sheets that are open, so it is rebuilt from the
				// depth rather than made once at the first push.
				ui.DynamicOn(depthSig.Get, func(d int) {
					for i := range d {
						under := float32(d - 1 - i)
						idx := i
						scale := 1 - 0.05*under
						lift := -t.Space(3) * under
						sheet := ui.Column().Style(
							style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(t.Space(16)), style.Bottom(0),
							style.Padding(t.Space(5)), style.Gap(t.Space(3)), style.Radius(t.Radius*2),
							style.Background(style.Palette.Background),
							style.Shadow(style.BoxShadow{X: 0, Y: -4, Blur: 24, Spread: 0, Color: kit.Shade(0.2)}),
							style.Origin(0.5, 0), style.ScaleX(scale), style.ScaleY(scale), style.Translate(0, lift),
							sheetExit,
						).Role(ui.RoleDialog).Label(titles[idx]).Disabled(under > 0).Key(idx)
						kit.Arrive(sheet, style.Transform{Y: t.Space(100)}, 0).Children(func() {
							heading(titles[idx], o.Close).OnClick(pop)
							page(idx)
						})
					}
				})
			})
		})
	})
	// A push opens a sheet and a pop closes one, so each way cues:
	// the old per-frame comparison did the same.
	ui.Watch(depthSig.Get, func(v, was int) {
		switch {
		case v > was:
			sound.Play(sound.Open)
		case v < was:
			sound.Play(sound.Close)
		default:
			return
		}
		kit.Log("SheetStack", "depth", "count", v)
	})
	return root
}
