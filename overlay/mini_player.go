package overlay

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MiniPlayerOptions tune a MiniPlayer.
type MiniPlayerOptions struct {
	Play, Pause string
}

// MiniPlayer is a floating play bar with progress.
func MiniPlayer(title, artist string, playing *bool, progress float32, o MiniPlayerOptions) ui.Element {
	c := ui.Current()
	if title == "" || playing == nil || math.IsNaN(float64(progress)) || progress < 0 || progress > 1 {
		panic(fmt.Sprintf("overlay: MiniPlayer %q needs playing and progress in 0..1", title))
	}
	def(&o.Play, "Play")
	def(&o.Pause, "Pause")
	t := ui.Untrack(c.Theme)
	// 首帧就挂上的浮层不走 s.Enter：引擎只在后面出现的元素上补入场，建好就
	// 在场的件直接落在静止位。所以滑入自己做：一个 0→1 的值把它从下方抬起来。
	rise := ui.NewAnimated(0, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut})
	// TODO(mygo 1.0): .MaxWidth(t.Space(110)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.MaxWidth(t.Space(110)), s.Radius(t.Radius*1.5), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)}), s.Overflow(s.Clip), s.Y(func() float32 { return (1 - rise.Get()) * t.Space(6) }), s.Opacity(func() float32 { return rise.Get() })).Role(ui.RoleGroup).Label(title)
	rise.Set(1)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad())).Children(func() {
			// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12))).Children(func() {
				ui.Icon(icon.Must("music")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
			})
			ui.Column().Style(s.Grow(1)).Children(func() {
				ui.Text(title).Style(s.FontWeight(s.Bold), s.SingleLine(true))
				if artist != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(artist).Style(s.FontSize(t.Rem(0.8)), s.SingleLine(true))
				}
			})
			// 按钮的字与图标跟着宿主的 *playing 走：1.0 的视图只画一次，
			// 所以读的是镜像信号而不是装配时的那一眼快照。
			play := hostValue(playing)
			name := func() string {
				if play.Get() {
					return o.Pause
				}
				return o.Play
			}
			glyph := func() string {
				if play.Get() {
					return "pause"
				}
				return "play"
			}
			b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(10)), s.Height(t.Space(10)), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
			bHot := wireHover(b)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentText, 0.12*unit(bHot.Get())) }, ui.Snappy).Get), s.TextColor(s.Palette.AccentText)).
				Children(func() {
					ui.Dynamic(func() {
						ui.Icon(icon.Must(glyph())).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					})
				})
			b.OnClick(func() {
				play.Set(!play.Get())
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("MiniPlayer", "playing", play.Peek())
			})
		})
		// TODO(mygo 1.0): .Height(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(0.5)), s.Background(s.Palette.Border)).Children(func() {
			prog := ui.AnimateTo(func() float32 { return progress }, ui.Smooth)
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Border)).Children(func() {
				ui.Box().Style(s.Height(s.Fill), s.Background(s.Palette.Accent), s.ScaleX(prog.Get), s.Origin(0, 0.5))
			})
		})
	})
	return root
}
