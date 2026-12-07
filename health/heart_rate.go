package health

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeartRateOptions word the card; Zones name resting, fat burn, cardio.
type HeartRateOptions struct {
	Title, Unit, Range string
	Zones              [3]string
}

// HeartRate beats at bpm over a line of recent samples.
//
// bpm 收 kit.IntValue：这是腕带每隔几秒报一次的活读数，收 int 会把数值、区间字样
// 和拍速全钉在装配那一刻。samples 是已经存下的历史，随卡片重建，不做反应式。
func HeartRate[V kit.IntValue](bpm V, samples []int, o HeartRateOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Heart rate")
	read := kit.ReadInt(bpm)
	if read() < 20 || read() > 250 || len(samples) < 2 {
		panic(fmt.Sprintf("health: HeartRate %q needs 20 to 250 bpm and two or more samples, got %d", o.Title, read()))
	}
	lo, hi := samples[0], samples[0]
	values := make([]float64, len(samples))
	for i, s := range samples {
		if s < 20 || s > 250 {
			panic(fmt.Sprintf("health: HeartRate %q sample %d is %d bpm", o.Title, i, s))
		}
		lo, hi = min(lo, s), max(hi, s)
		values[i] = float64(s)
	}
	def(&o.Unit, "bpm")
	def(&o.Range, "%d–%d bpm")
	for i, z := range [...]string{"Resting", "Fat burn", "Cardio"} {
		def(&o.Zones[i], z)
	}
	t := c.Theme()
	// 区间由心率落在哪个阈值段决定，收进一条 memo：心率跨过阈值那一刻，数字、chip 与
	// 拍速一起换，不必谁去通知谁。
	zone := ui.NewMemo(func() int {
		switch {
		case read() >= 140:
			return 2
		case read() >= 100:
			return 1
		}
		return 0
	})
	inks := [3]style.Color{style.Palette.Success, style.Palette.Warning, style.Palette.Danger}
	// 一拍的长度由 bpm 定：帧序列只给 0→1 的进度，缩放要在拍头那 20% 里从 1.2 落回 1，
	// 剩下的时间屏住。Loop 的周期定死，装不进「心率变了换拍速」，所以这里做一条
	// Keyframes，bpm 一跳就在同一条动画上重播新序列——换帧而不换对象，LivePose 照跟。
	pulse := func(v int) []ui.Keyframe {
		return []ui.Keyframe{{Value: 0}, {At: time.Duration(float64(time.Minute) / float64(v)), Value: 1, Ease: ui.Linear}}
	}
	thump := ui.Keyframes(pulse(read()), ui.KeyframeOptions{Repeat: ui.RepeatForever})
	ui.Watch(read, func(v, _ int) { thump.Play(pulse(v), ui.KeyframeOptions{Repeat: ui.RepeatForever}) })
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): .Background(style.Palette.Danger.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			beat := ui.Box().Style(style.Width(t.Space(11)), style.Height(t.Space(11))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Danger.Alpha(0.12)), style.TextColor(style.Palette.Danger))
			beat.Children(func() {
				g := glyph("heart", 22)
				// LivePose 在绘制期跟随，既不改样式也不重排；心跳每帧都要换缩放，
				// 走属性绑定等于每帧重建一份样式。
				g.Style(ui.LivePose(func() style.Transform {
					v := thump.Get()
					return style.Transform{Scale: 1 + 0.2*max(0, 1-v*5)}
				}))
			})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Title).Style(style.FontSize(t.Rem(0.72)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.End)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(func() string { return fmt.Sprint(read()) }).Style(style.FontSize(t.Rem(1.6)), style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Unit).Style(style.FontSize(t.Rem(0.78)), style.NoShrink(true))
				})
			})
			// chip 收的是纯文本，换区间得重建这块；key 取区间号，颜色按同一个号现取——
			// DynamicOn 的内容函数不跟踪，读 memo 只会读一次。
			ui.DynamicOn(zone.Get, func(z int) { kit.Chip(o.Zones[z], inks[z]) })
		})
		trend(values, float64(lo)-5, float64(hi)+5, style.Palette.Danger, t.Space(20), math.NaN())
		// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(fmt.Sprintf(o.Range, lo, hi)).Style(style.FontSize(t.Rem(0.72)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
	})
	return root
}
