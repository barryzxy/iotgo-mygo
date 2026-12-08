package geo

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PinOptions tint the pin: accent, good, warning, bad.
type PinOptions struct{ Tint int }

// Pin is a map pin that drops again; cue Drop.
func Pin(label string, o PinOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(label) == "" || o.Tint < 0 || o.Tint > 3 {
		panic(fmt.Sprintf("geo: Pin %q needs a label and tint 0 to 3", label))
	}
	t := ui.Untrack(c.Theme)
	ink := [4]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}[o.Tint]
	//// The hover is a signal rather than a poll: 1.0 gives no Hovered()
	//// to ask each frame, and the wash under the label wants to ease
	//// with it, which a state attribute does but a color animation follows better.
	over := ui.NewSignal(false)
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(t.Space(0.5)), s.Padding(t.Space(1)), s.Radius(t.Radius)))
	b.OnHover(func(in bool) { over.Set(in) })
	// The drops counted here are only for the log: what the picture follows is the
	// keyframe sequence, replayed on every click, so no re-key is needed to make the
	// pin fall again.
	var drops int
	// 1.0 的 Play 接着屏幕上的值起步（sequence.from），第一帧的值只在再播一轮时
	// 才算数；所以「先弹起、再落下」得把弹起写成一段真的补间，光把 8 填在首帧会被
	// 起点 0 盖掉，整个序列就一次也不动。
	frames := []ui.Keyframe{
		{Value: 0},
		{At: 40 * time.Millisecond, Value: t.Space(8), Ease: ui.EaseOut},
		{At: 300 * time.Millisecond, Value: 0, Ease: ui.EaseIn},
		{At: 380 * time.Millisecond, Value: t.Space(1.5), Ease: ui.EaseOut},
		{At: 460 * time.Millisecond, Value: 0, Ease: ui.EaseIn},
	}
	lift := ui.Keyframes(frames)
	b.OnClick(func() {
		drops++
		lift.Play(frames)
		sound.Play(sound.Drop)
		kit.Log("Pin", "dropped", "drops", drops)
		// OnChange is the slot a host listens on; OnClick is taken by the drop
		// itself, and a second OnClick would replace it rather than add to it.
		b.SetChanged()
	})
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(over.Get())) }, ui.Snappy).Get))
	return b.Children(func() {
		box := ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(16))).Style(s.NoShrink(true))
		// A Draw does not track signals, so the falling pin asks for its own frames
		// until the sequence rests, and paints whatever height it has reached.
		ui.Watch(lift.Get, func(_, _ float32) { box.Repaint() })
		// Draw clips to nothing of its own, so kit.Inside keeps the pin inside the box.
		box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			size := t.Space(4)
			tip := r.Y + r.H - size*0.5
			lifted := lift.Peek()
			shadow := float32(1) - min(1, lifted/t.Space(8))*0.7
			var under ui.Path
			p.FillPath(under.Circle(r.X+r.W/2, tip, size*0.45*shadow), s.Palette.Text.Alpha(0.18*shadow))
			pin(p, r.X+r.W/2, tip-lifted, size, ink, s.Palette.Background)
		}))
		ui.Text(label).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
	})
}
