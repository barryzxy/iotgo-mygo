package motion

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberTickerOptions tune a NumberTicker.
type NumberTickerOptions struct {
	From   float64
	Format string
	Group  bool
}

var tickCount = ui.Animation{Duration: 800 * time.Millisecond, Ease: ui.EaseOut}

// NumberTicker counts to value with easing, from where it shows.
func NumberTicker(read func() float64, o NumberTickerOptions) ui.Element {
	if read == nil {
		panic("motion: NumberTicker needs a value")
	}
	finite("NumberTicker", o.From)
	if o.Format == "" {
		o.Format = "%.0f"
	}
	root := ui.Box()
	// 显示的就是动画值：目标一改就从当下数过去，挂载这帧还停在 From。
	shown := ui.NewAnimated(float32(o.From), tickCount)
	open := true
	ui.Watch(read, func(v, _ float64) {
		got := float32(v)
		// 校验跟着读数走：视图体内不替宿主读一次，首帧照样在这轮里 panic。
		finite("NumberTicker", v)
		if open {
			open = false
			if got != shown.Peek() {
				// 起跑留到下一帧：首帧画的是起手值，不是数到一半。
				ui.OnFrame(func(ui.Frame) bool {
					shown.Set(got)
					return false
				})
			}
			return
		}
		shown.Set(got)
	})
	text := func() string { return renderNumber(o.Format, float64(shown.Get()), o.Group) }
	return root.Children(func() {
		ui.Text(text).Style(s.FontFeatures("tnum")).Label(text)
	})
}

func renderNumber(format string, v float64, group bool) string {
	out := fmt.Sprintf(format, v)
	if !group {
		return out
	}
	neg := false
	if strings.HasPrefix(out, "-") {
		neg, out = true, out[1:]
	}
	intPart, frac := out, ""
	if i := strings.IndexByte(out, '.'); i >= 0 {
		intPart, frac = out[:i], out[i:]
	}
	var buf []byte
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			buf = append(buf, ',')
		}
		buf = append(buf, byte(c))
	}
	res := string(buf) + frac
	if neg {
		res = "-" + res
	}
	return res
}
