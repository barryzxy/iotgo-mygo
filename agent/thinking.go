package agent

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/fx"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThinkingOptions tune a Thinking label.
type ThinkingOptions struct {
	Label  string
	Format string
}

// Thinking is a shimmering label with the elapsed time.
func Thinking(since time.Time, o ThinkingOptions) ui.Element {
	c := ui.Current()
	if since.IsZero() {
		panic("agent: Thinking needs a start time")
	}
	def(&o.Label, "Thinking")
	def(&o.Format, "%ds")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(3)), style.Radius(999), style.Background(style.Palette.Surface)).Role(ui.RoleStatus).Label(o.Label)
	// 计时器自己维护的状态：Effect 的首轮在装配期就跑，写上走 OwnedWrite 报备。
	sec := ui.NewSignal(int64(0)).OwnedWrite()
	ui.Effect(func() {
		var cancel func()
		var tick func()
		tick = func() {
			sec.Set(int64(max(0, c.Now().Sub(since)) / time.Second))
			cancel = c.After(time.Second-c.Now().Sub(since)%time.Second, tick)
		}
		tick()
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	})
	pulse := ui.Loop(1400*time.Millisecond, ui.Linear)
	return root.Children(func() {
		ui.DynamicOn(sec.Get, func(v int64) {
			brain := ui.Icon(icon.Must("brain")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Accent))
			// 呼吸走绑定：pulse 每帧推一格，取一次就只是建件那一刻的值。
			beat := func() float32 { return 1 + 0.08*float32(math.Sin(2*math.Pi*float64(pulse.Get()))) }
			brain.Style(style.ScaleX(beat), style.ScaleY(beat))
			fx.ShinyText(o.Label)
			kit.Numeric(fmt.Sprintf(o.Format, v)).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted))
		})
	})
}
