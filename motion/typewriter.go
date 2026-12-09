package motion

import (
	"strings"
	"time"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TypewriterOptions tune a Typewriter.
type TypewriterOptions struct {
	Every time.Duration
}

var blink = []ui.Keyframe{{Value: 1}, {At: 500 * time.Millisecond, Value: 1}, {At: 520 * time.Millisecond, Value: 0},
	{At: 1000 * time.Millisecond, Value: 0}, {At: 1020 * time.Millisecond, Value: 1}}

// Typewriter types text letter by letter, ticking per word.
func Typewriter(read func() string, o TypewriterOptions) ui.Element {
	if read == nil || o.Every < 0 {
		panic("motion: Typewriter needs text and a positive Every")
	}
	if o.Every == 0 {
		o.Every = 50 * time.Millisecond
	}
	return ui.Box().Children(func() {
		ui.DynamicOn(read, func(text string) {
			if text == "" {
				panic("motion: Typewriter needs text")
			}
			t := ui.Untrack(ui.Current().Theme)
			runes := []rune(text)
			prog := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: time.Duration(len(runes)) * o.Every, Value: float32(len(runes)), Ease: ui.Linear}})
			typed := ui.NewSignal(0)
			// 键程是逐帧推进的动画，装配那一趟也要跑一次 apply。这里不出声靠的是 prev
			// 恰好等于 0，而不是靠判断；换成比上一趟，宿主重装配整页时就不必再赌种子的
			// 起始值。
			kit.WhenMoved(prog.Get, func(v, prev float32) {
				n := int(v)
				pn := int(prev)
				if n <= pn {
					return
				}
				shown := string(runes[:n])
				done := len(strings.Fields(shown))
				if n < len(runes) && n > 0 && !unicode.IsSpace(runes[n-1]) && !unicode.IsSpace(runes[n]) {
					done--
				}
				for typed.Get() < done {
					typed.Set(typed.Get() + 1)
					sound.Play(sound.Tick)
				}
			})
			caretBlink := loopAnim(blink)
			ui.Row().Key(text).Style(s.Align(s.Center)).Children(func() {
				ui.Text(func() string {
					n := int(prog.Get())
					if n > len(runes) {
						n = len(runes)
					}
					return string(runes[:n])
				}).Label(text)
				ui.Box().Style(s.Width(t.Space(0.5)), s.Height(t.Rem(1.2)), s.Radius(t.Space(0.25)), s.Background(s.Palette.Accent), ui.LiveOpacity(caretBlink.Get))
			})
		})
	})
}
