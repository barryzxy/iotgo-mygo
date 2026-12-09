package home

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VacuumState 表示扫地机运行阶段。
type VacuumState int

const (
	Docked VacuumState = iota
	Cleaning
	Returning
)

// VacuumOptions 文案化扫地机；States 从 docked 到 returning。
type VacuumOptions struct {
	Room, Start, Dock, Battery string
	States                     [3]string
}

// Vacuum 启动并回充扫地机；cue Tap。
func Vacuum(name string, state *VacuumState, battery float64, o VacuumOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || state == nil || *state < Docked || *state > Returning || !(battery >= 0 && battery <= 1) {
		panic(fmt.Sprintf("home: Vacuum %q needs a known state and a battery of 0 to 1", name))
	}
	def(&o.Start, "Start")
	def(&o.Dock, "Dock")
	def(&o.Battery, "%d%%")
	for i, s := range [...]string{"Docked", "Cleaning", "Returning"} {
		def(&o.States[i], s)
	}
	t := ui.Untrack(c.Theme)
	stateSig := ptr(state)
	inks := [3]style.Color{style.Palette.TextMuted, style.Palette.Accent, style.Palette.Warning}
	charge := style.Palette.Success
	switch {
	case battery < 0.2:
		charge = style.Palette.Danger
	case battery < 0.5:
		charge = style.Palette.Warning
	}
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			// tile 以 binding 取 tint 与 lit，状态
			// 变化时原位变色。
			tile("bot", func() style.Color { return inks[stateSig.Get()] }, t.Space(10),
				func() bool { return stateSig.Get() != Docked })
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.25))).Children(func() {
				ui.Text(name).Style(style.FontSize(t.Rem(0.9)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
					// 状态变时文字再入场：Dynamic 重跑子树，
					// 所读 signal 触发时重放入场动画。
					ui.Dynamic(func() {
						st := stateSig.Get()
						kit.Arrive(ui.Text(o.States[st]).Style(style.FontSize(t.Rem(0.74)), style.FontWeight(style.Bold), style.TextColor(inks[st]), style.NoShrink(true)), style.Transform{Y: t.Space(1)}, 0).Key(st)
					})
					if o.Room != "" {
						kit.Muted(o.Room).Style(style.FontSize(t.Rem(0.72)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					}
				})
			})
			ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center), style.TextColor(charge)).Children(func() {
				glyph("battery-charging", 16)
				kit.Numeric(fmt.Sprintf(o.Battery, int(math.Round(battery*100)))).Style(style.FontSize(t.Rem(0.76)), style.FontWeight(style.Bold), style.NoShrink(true))
			})
		})
		floor := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(24)), style.Radius(t.Radius), style.Background(style.Palette.SurfaceHover.Alpha(0.6)))
		// 清扫环仅在清扫时运行；停止则不索要帧，
		// 空闲扫地机不会持续重绘窗口。
		sweep := ui.Loop(9*time.Second, ui.Linear)
		orbit := func(st VacuumState) {
			if st == Cleaning {
				sweep.Play([]ui.Keyframe{{At: 0, Value: 0}, {At: 9 * time.Second, Value: 1}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
			} else {
				sweep.Stop()
				sweep.Jump(0)
			}
		}
		orbit(*state)
		ui.Watch(stateSig.Get, func(v, _ VacuumState) { orbit(v) })
		home := ui.AnimateTo(func() float32 { return unit(stateSig.Get() != Cleaning) }, ui.Animation{Duration: 1200 * time.Millisecond, Ease: ui.EaseInOut})
		// 正文墨色用颜色补间跟状态，而非重建。
		ink := ui.AnimateColorTo(func() style.Color { return inks[stateSig.Get()] }, ui.Snappy)
		floor.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			pad, rr := t.Space(3), t.Space(2.5)
			dock := ui.Rect{X: r.X + pad, Y: r.Y + r.H - pad - rr, W: rr * 2, H: rr}
			p.Fill(dock, style.Palette.Border, t.Space(0.5))
			// 割草机路径：来回四趟。
			lane := float64(sweep.Get()) * 4
			pass := math.Floor(lane)
			f := float32(lane - pass)
			if int(pass)%2 == 1 {
				f = 1 - f
			}
			x0, x1 := r.X+pad+rr, r.X+r.W-pad-rr
			y := r.Y + pad + rr + (r.H-2*pad-2*rr)*float32(pass)/3
			bx, by := x0+(x1-x0)*f, y
			dx, dy := dock.X+rr, dock.Y-rr*0.2
			hv := home.Get()
			x, yy := bx+(dx-bx)*hv, by+(dy-by)*hv
			p.FillPath(ring(x, yy, rr), style.Palette.Background)
			p.StrokePath(ring(x, yy, rr), t.Space(0.5), ink.Get())
			p.FillPath(ring(x, yy-rr*0.45, rr*0.22), ink.Get())
		}))
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			// ok 为 binding，运行
			// 状态一变按钮即灰。Disabled 读反值——
			// ok 为 false 时按钮关闭，故此处取反。
			act := func(label, mark string, ok func() bool, next VacuumState) {
				b := kit.Press(ui.ButtonBase().Label(label).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Padding(t.Space(2), t.Space(3)), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Disabled(func() bool { return !ok() })).Key(label)
				hover := wireHover(b)
				b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, unit(hover.Get())) }, ui.Snappy).Get))
				b.Children(func() {
					ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
						glyph(mark, 14)
						ui.Text(label).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.NoShrink(true))
					})
				})
				b.OnClick(func() {
					if ok() {
						stateSig.Set(next)
						sound.Play(sound.Tap)
						kit.Log("Vacuum", "state", "to", int(next))
					}
				})
			}
			act(o.Start, "play", func() bool { return stateSig.Get() != Cleaning }, Cleaning)
			act(o.Dock, "house", func() bool { return stateSig.Get() == Cleaning }, Returning)
		})
	})
	return root
}
