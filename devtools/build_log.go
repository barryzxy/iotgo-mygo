package devtools

import (
	"fmt"
	"maps"
	"math"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BuildStep is one build stage with its output.
type BuildStep struct {
	Name     string
	State    StepState
	Duration time.Duration
	Lines    []string
}

// BuildLogOptions word the panel.
type BuildLogOptions struct{ Title, Running, Passed, Failed string }

// BuildLog shows timed build steps; folds report changes; cue Toggle.
func BuildLog(steps []BuildStep, o BuildLogOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Build")
	if len(steps) == 0 {
		panic(fmt.Sprintf("devtools: BuildLog %q needs steps", o.Title))
	}
	names := make([]string, len(steps))
	var total time.Duration
	failed, busy := false, false
	for i, s := range steps {
		if s.State < StepPending || s.State > StepFailed || s.Duration < 0 {
			panic(fmt.Sprintf("devtools: BuildLog %q needs a state and a non-negative time", s.Name))
		}
		if s.Duration > math.MaxInt64-total {
			panic(fmt.Sprintf("devtools: BuildLog %q total time overflows", o.Title))
		}
		total += s.Duration
		failed = failed || s.State == StepFailed
		busy = busy || s.State == StepRunning || s.State == StepPending
		names[i] = s.Name
	}
	unique("BuildLog", names)
	def(&o.Running, "Running")
	def(&o.Passed, "Passed")
	def(&o.Failed, "Failed")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	// 折叠状态按步骤名记着：map 不是 comparable，配 maps.Equal 才「相等就不唤醒」。
	open := ui.NewSignalFunc(map[string]bool{}, maps.Equal)
	root.Children(func() {
		kit.CardHead("hammer", o.Title, func() {
			kit.Muted(took(total)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.7)), style.NoShrink(true))
			switch {
			case failed:
				kit.Chip(o.Failed, style.Palette.Danger)
			case busy:
				kit.Chip(o.Running, style.Palette.Accent)
			default:
				kit.Chip(o.Passed, style.Palette.Success)
			}
		})
		list := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, s := range steps {
				step := ui.Column().Style(style.Width(style.Fill)).Key(s.Name)
				kit.Stagger(list, step, i).Children(func() {
					// 展开与否是信号：这一支跟着读数重建，折起来的内容也一起走。
					ui.Dynamic(func() {
						shown, set := open.Get()[s.Name]
						if !set {
							shown = s.State == StepFailed
						}
						shown = shown && len(s.Lines) > 0
						turn := ui.AnimateTo(func() float32 { return 90 * unit(shown) }, ui.Snappy)
						head := func() {
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
								glyph("chevron-right", 14).Style(style.TextColor(style.Palette.TextMuted), style.Opacity(unit(len(s.Lines) > 0)), style.Rotate(turn.Get))
								stepMark(s.State)
								ink := style.Palette.Text
								if s.State == StepFailed {
									ink = style.Palette.Danger
								}
								ui.Text(s.Name).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.TextColor(ink), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
								if s.State != StepPending {
									kit.Numeric(took(s.Duration)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.7)), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
								}
							})
						}
						if len(s.Lines) == 0 {
							ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(2))).Children(head)
							return
						}
						b := kit.Press(ui.ButtonBase().Label(s.Name).Style(style.Width(style.Fill), style.Padding(t.Space(2)), style.Radius(t.Radius)).Expanded(shown))
						bHot := kit.Hover(
							b)

						b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
						b.Children(head)
						b.OnClick(func() {
							// 按下的是这一帧看到的行：照着它翻，别照着新读到的算。
							next := maps.Clone(open.Peek())
							if next == nil {
								next = map[string]bool{}
							}
							next[s.Name] = !shown
							open.Set(next)
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("BuildLog", "toggled", "index", i, "open", !shown)
						})
						layout.Collapse(func() bool { return shown }, func() { buildLines(s.Lines) })
					})
				})
			}
		})
	})
	return root
}

// buildLines is numbered build output.
func buildLines(lines []string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// Padding indents; a margin beside FillWidth overflows.
	ui.Column().Style(style.Width(style.Fill), style.Padding(0, 0, t.Space(1.5), t.Space(7))).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(2.5)), style.Radius(t.Radius), style.Background(style.Palette.SurfaceHover.Alpha(0.7))).Children(func() {
			for i, l := range lines {
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5))).Children(func() {
					kit.Muted(strconv.Itoa(i+1)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.68)), style.Width(t.Space(6)), style.NoShrink(true), style.TextAlign(style.End))
					ui.Text(l).Style(style.Font("monospace"), style.FontSize(t.Rem(0.7)), style.Grow(1), style.MinWidth(0))
				})
			}
		})
	})
}
