package agent

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoiceOrbOptions name the orb.
type VoiceOrbOptions struct {
	Label string
}

// VoiceOrb is an orb whose size follows a level.
func VoiceOrb(level func() float64, o VoiceOrbOptions) ui.Element {
	c := ui.Current()
	lv := level()
	if !(lv >= 0 && lv <= 1) {
		panic(fmt.Sprintf("agent: VoiceOrb needs a level from 0 to 1, got %v", lv))
	}
	def(&o.Label, "Voice level")
	t := ui.Untrack(c.Theme)
	side := t.Space(24)
	live := ui.NewSignal(lv)
	ui.OnFrame(func(ui.Frame) bool {
		if v := level(); v != live.Get() {
			live.Set(v)
		}
		return true
	})
	root := ui.Box().Style(s.Width(side), s.Height(side)).Style(s.NoShrink(true)).Role(ui.RoleMeter).Label(o.Label).Range(0, 1, level())
	breathLoop := ui.Loop(2400*time.Millisecond, ui.Linear)
	root.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		_ = live.Get()
		cx, cy, full := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)/2
		breath := float32(0.5 + 0.5*math.Sin(2*math.Pi*float64(breathLoop.Get())))
		lv := float32(level())
		core := full * (0.1 + 0.9*lv)
		core *= float32(1 + 0.06*breath)
		p.Fill(ui.Rect{X: cx - core, Y: cy - core, W: 2 * core, H: 2 * core}, s.Palette.Accent, 999)
		hi := core * 0.45
		p.Fill(ui.Rect{X: cx - core*0.5, Y: cy - core*0.6, W: hi, H: hi}, s.Palette.AccentText.Alpha(0.35), 999)
		p.RepaintNext()
	}))
	return root
}
