package game

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlotMachineOptions word the machine; Rand returns 0 to n-1.
type SlotMachineOptions struct {
	Spin, Win string
	Rand      func(n int) int
}

// SlotMachine spins three reels; each stop plays Tick.
func SlotMachine(symbols []string, reels *[3]int, o SlotMachineOptions) ui.Element {
	c := ui.Current()
	def(&o.Spin, "Spin")
	n := len(symbols)
	if reels == nil || n < 3 || n > 10 {
		panic(fmt.Sprintf("game: SlotMachine %q needs 3 to 10 symbols and reels", o.Spin))
	}
	unique("SlotMachine", symbols)
	for i, r := range reels {
		if r < 0 || r >= n {
			panic(fmt.Sprintf("game: SlotMachine %q reel %d shows %d of %d symbols", o.Spin, i, r, n))
		}
	}
	def(&o.Win, "Three of a kind!")
	if o.Rand == nil {
		o.Rand = pick
	}
	t := ui.Untrack(c.Theme)
	cell := t.Space(16)
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	// 转了第几次、停了几格、上一轮停在哪都住进信号：三只轮子与按钮跟着它们走。
	spin := ui.NewSignal(0)
	from := ui.NewSignal(*reels)
	stopped := ui.NewSignal(3)
	// 轮面归宿主：外部改 *reels 也要落到画上，所以轮子读信号，50 毫秒一轮回灌。
	reelsSig := hostLive(func() [3]int { return *reels })
	root.Children(func() {
		frame := ui.Row().Style(s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius*1.5), s.Background(t.Text.Mix(t.Background, 0.12)))
		frame.Children(func() {
			// 键带上轮面的三个数：宿主换了题面（不按旋转键）也重画一次，且仍是静态轮子。
			ui.DynamicOn(func() [2]int {
				r := reelsSig.Get()
				return [2]int{spin.Get(), r[0]*100 + r[1]*10 + r[2]}
			}, func(k [2]int) {
				prev := from.Peek()
				to := reelsSig.Peek()
				moving := k[0] > 0 && stopped.Peek() < 3
				for i := range 3 {
					reel(symbols, prev[i], to[i], moving, i, cell, stopped).Key(i)
				}
			})
		})
		ui.DynamicOn(func() bool {
			r := reelsSig.Get()
			return stopped.Get() == 3 && r[0] == r[1] && r[1] == r[2]
		}, func(win bool) {
			if win {
				kit.Arrive(kit.Chip(o.Win, s.Palette.Success), s.Transform{Scale: 0.6}, 0)
			}
		})
		b := kit.Press(ui.ButtonBase().Label(o.Spin).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)).Disabled(func() bool { return stopped.Get() < 3 })).Key("spin")
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
		b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("cherry", 16)
				ui.Text(o.Spin).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		b.OnClick(func() {
			if stopped.Peek() < 3 {
				return
			}
			prev := *reels
			for i := range *reels {
				r := o.Rand(n)
				if r < 0 || r >= n {
					panic(fmt.Sprintf("game: SlotMachine %q Rand gave %d for %d symbols", o.Spin, r, n))
				}
				(*reels)[i] = r
			}
			from.Set(prev)
			reelsSig.Set(*reels)
			stopped.Set(0)
			spin.Set(spin.Peek() + 1)
			kit.Log("SlotMachine", "spun", "reels", *reels)
		})
	})
	return root
}

// reel rolls between symbols; its stop plays Tick.
func reel(symbols []string, from, to int, moving bool, i int, cell float32, stopped *ui.Signal[int]) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	n := len(symbols)
	window := ui.Box().Style(s.Width(cell), s.Height(cell*1.25)).Style(s.NoShrink(true), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Background))
	if !moving {
		window.Children(func() {
			for k := range 2 {
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(cell*0.125+float32(k)*cell), s.Align(s.Center), s.Justify(s.Center)).Style(s.Width(cell), s.Height(cell)).Children(func() {
					glyph(symbols[(to+k)%n], cell*0.55).Style(s.TextColor(s.Palette.Text))
				})
			}
		})
		return window
	}
	roll := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: time.Duration(900+350*i) * time.Millisecond, Value: 1}})
	// 转满一圈落地：停稳这一格时计数往前进，最后一格停下时结果才亮出来。挡重复靠的是
	// stopped 这个计数，不是 ui.Watch 交来的 was——那一趟的 prev 恒为零值，等于没挡。
	// 换成 kit.WhenMoved 后「值翻了」这件事由上一趟的读数说话，与整页重装配无关。
	kit.WhenMoved(func() bool { return roll.Get() >= 1 }, func(done, _ bool) {
		if !done || stopped.Peek() != i {
			return
		}
		stopped.Set(i + 1)
		sound.Play(sound.Tick)
	})
	// 整条符号带只上移不换字形：走满整数圈后按圈长回卷，画面看不出接缝。
	travel := float64((2+i)*n + (to-from+n)%n)
	pos := func() float64 {
		u := float64(roll.Get())
		return math.Mod(travel*(1-math.Pow(1-u, 3)), float64(n))
	}
	window.Children(func() {
		for k := range 2 * n {
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Align(s.Center), s.Justify(s.Center)).Style(s.Width(cell), s.Height(cell)).
				Style(s.Y(func() float32 { return cell*0.125 + (float32(k)-float32(pos()))*cell })).Children(func() {
				glyph(symbols[(from+k)%n], cell*0.55).Style(s.TextColor(s.Palette.Text))
			})
		}
	})
	return window
}
