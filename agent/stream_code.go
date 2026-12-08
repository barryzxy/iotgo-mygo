package agent

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StreamCodeOptions name the copy button.
type StreamCodeOptions struct {
	Copy string
}

// StreamCode is a code block filling as it streams.
func StreamCode(lang, code string, done func() bool, o StreamCodeOptions) (root, copy ui.Element) {
	c := ui.Current()
	if lang == "" || code == "" {
		panic(fmt.Sprintf("agent: StreamCode %q needs a language and code", lang))
	}
	def(&o.Copy, "Copy")
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(lang)
	tick := ui.NewSignal(0)
	// 减少动效是窗口偏好，建件读一次：代码要么逐行敲出来要么一次给全。
	reduce := ui.Untrack(c.Preferences).ReduceMotion
	if !done() && !reduce {
		start := c.Now()
		const step = 60 * time.Millisecond
		ui.Effect(func() {
			var cancel func()
			var again func()
			again = func() {
				tick.Set(int(c.Now().Sub(start) / step))
				if prefixLines(code, tick.Get()) != code {
					cancel = c.After(step, again)
				}
			}
			again()
			ui.OnCleanup(func() {
				if cancel != nil {
					cancel()
				}
			})
		})
	}
	dgen := extGen(done)
	root.Children(func() {
		ui.DynamicOn(func() int { _ = dgen.Get(); return tick.Get() }, func(int) {
			streaming := !done() && !reduce
			shown := code
			if streaming {
				// 值由上面的 DynamicOn 盯着，这里取现值即可。
				shown = prefixLines(code, tick.Peek())
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), s.Background(s.Palette.
				SurfaceHover)).Children(func() {
				ui.Icon(icon.Must("file-code")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				kit.Muted(lang).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true))
				copy = button.CopyButton(o.Copy, code).Disabled(func() bool { return !done() && len(shown) < len(code) })
			})
			lines := strings.Split(strings.TrimSuffix(shown, "\n"), "\n")
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(80)), s.Padding(t.Space(2), t.Space(3))).Children(func() {
				for i, l := range lines {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Key(i)
					kit.Arrive(row, s.Transform{X: -t.Space(1)}, 0).Children(func() {
						kit.Numeric(strconv.Itoa(i+1)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.Width(t.Space(5)), s.NoShrink(true))
						ui.Text(strings.ReplaceAll(l, "	", "    ")).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
						if streaming && i == len(lines)-1 {
							caret := ui.Box().Style(s.Width(t.Space(0.5)), s.Height(t.Rem(0.9)), s.NoShrink(true), s.Background(s.Palette.Accent))
							blink := ui.Loop(time.Second, ui.Linear)
							caret.Style(s.Opacity(func() float32 { return unit(blink.Get() < 0.6) }))
						}
					})
				}
			})
		})
	})
	return root, copy
}
