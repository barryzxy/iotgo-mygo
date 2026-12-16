package motion

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var arrive = []ui.Keyframe{{Value: 0}, {At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}

// replay drops first: a replay starts from the shown value.
func replay(d time.Duration, ease ui.Easing) []ui.Keyframe {
	return []ui.Keyframe{{Value: 0}, {At: time.Millisecond, Value: 0}, {At: d, Value: 1, Ease: ease}}
}

// staggerReplay keeps zero at the start, then runs seg after delay.
func staggerReplay(delay time.Duration, seg []ui.Keyframe) []ui.Keyframe {
	out := []ui.Keyframe{{Value: 0}, {At: delay, Value: 0}}
	for _, f := range seg {
		if f.At == 0 && f.Value == 0 {
			continue
		}
		f.At += delay
		out = append(out, f)
	}
	return out
}

// forever repeats a sequence while built.
var forever = ui.KeyframeOptions{Repeat: ui.RepeatForever}

// still reports that the desktop asks for less motion. A component body runs
// once, so a read there is the setting as the component was made, and Untrack
// says so; bindings that must stop the moment the setting changes use
// prefersStill instead.
func still() bool { return ui.Untrack(prefersStill) }

// prefersStill is the tracked twin of still: read inside a style binding or a
// ui.Watch compute, it re-runs when the desktop asks for less motion
// (stillUnderReduceMotion turns that on mid-run and expects the loop to stop).
func prefersStill() bool {
	c := ui.Current()
	return c.Preferences().ReduceMotion
}

// enterOnce eases from 0 to 1 as the component appears.
func enterOnce() *ui.Animated {
	return enterFrames(replay(200*time.Millisecond, ui.EaseOut))
}

// loopAnim repeats frames; under reduced motion it rests on the last value.
func loopAnim(frames []ui.Keyframe) *ui.Animated {
	if still() {
		last := frames[len(frames)-1].Value
		return ui.Keyframes([]ui.Keyframe{{Value: last}, {At: time.Millisecond, Value: last}})
	}
	return ui.Keyframes(frames, forever)
}

// enterDelay holds an entrance for the frame that built it, so that the first
// frame painted still shows where its frames begin.
const enterDelay = 16 * time.Millisecond

// park holds a sequence on its opening value until it is played again.
func park(v float32) *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{Value: v}, {At: time.Millisecond, Value: v}})
}

// enterFrames plays frames from the frame the element first shows, not the one
// that built it: the first painted frame still holds the opening value.
func enterFrames(frames []ui.Keyframe) *ui.Animated {
	return ui.Keyframes(frames, ui.KeyframeOptions{Delay: enterDelay})
}

// runFrames plays frames as the element appears and again whenever run advances.
func runFrames(run *ui.Signal[uint64], frames []ui.Keyframe) *ui.Animated {
	a := enterFrames(frames)
	watchRun(run, a, frames, true)
	return a
}

// onChange plays frames whenever run leaves the value it was built with.
func onChange(run *ui.Signal[uint64], frames []ui.Keyframe) func() float32 {
	return awaitFrames(run, frames).Get
}

// awaitFrames rests on the opening value until run leaves the value it was built with.
func awaitFrames(run *ui.Signal[uint64], frames []ui.Keyframe) *ui.Animated {
	a := park(frames[0].Value)
	watchRun(run, a, frames, false)
	return a
}

// watchRun replays frames on each run advance; asBuilt says whether the value
// the element was built with counts as a change.
func watchRun(run *ui.Signal[uint64], a *ui.Animated, frames []ui.Keyframe, asBuilt bool) {
	built := run.Peek()
	open := true
	ui.Watch(run.Get, func(v, prev uint64) {
		if open {
			open = false
			return
		}
		if v == prev || (!asBuilt && v == built) {
			return
		}
		a.Play(frames)
	})
}

// crossFade swaps keyed children with a short opacity transition.
var crossFade = style.Of(
	style.Enter(style.Opacity(0)),
	style.Exit(style.Opacity(0)),
	ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true}),
)

// listArrive slides new list rows in and collapses removed ones.
func listArrive(t *ui.Theme) style.Attr {
	return style.Of(
		style.Enter(style.Translate(0, -t.Space(4))),
		style.Exit(style.Collapse(true)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Size: true}),
	)
}

// slideSwap moves keyed children vertically between pages.
func slideSwap(h float32) style.Attr {
	return style.Of(
		style.Enter(style.Translate(0, h)),
		style.Exit(style.Translate(0, -h)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Size: true}),
	)
}

// shuffleSlide keeps sibling order changes smooth.
var shuffleSlide = style.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Size: true}))

// fadeSwap is an empty enter/exit for opacity-only child swaps.
var fadeSwap = crossFade

// ptrBool mirrors host *bool in a signal and writes changes back.
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("motion: nil bool state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ bool) { *ptr = v })
	ui.OnFrame(func(ui.Frame) bool {
		if v := *ptr; sig.Peek() != v {
			sig.Set(v)
		}
		return true
	})
	return sig
}

// ptrString mirrors host *string in a signal.
//
// 轮询与回写都交给 kit.MirrorPtr，本包只留 nil 检查与那句带包名的 panic：
// 视图只装配一轮，宿主从别处写进 query 的那一份得有人每 tick 回头读一遍，
// 不然输入框读到的还是装配那一刻的旧值。
func ptrString(ptr *string) *ui.Signal[string] {
	if ptr == nil {
		panic("motion: nil string state")
	}
	return kit.MirrorPtr(ptr)
}

// finite panics on NaN or infinite v.
func finite(component string, v float64) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		panic("motion: " + component + " needs finite numbers")
	}
}

// unique panics unless items are non-empty, distinct texts.
func unique(component string, items []string) {
	if len(items) == 0 {
		panic("motion: " + component + " needs items")
	}
	if len(set(items)) != len(items) || set(items)[""] {
		panic("motion: " + component + " items need distinct text")
	}
}

// set holds each item once.
func set(items []string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, s := range items {
		m[s] = true
	}
	return m
}

// unit converts on to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// identity is 0 through n-1 in order.
func identity(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// positive checks a size knob; zero means fallback.
func positive(component, field string, v, fallback float32) float32 {
	finite(component, float64(v))
	if v < 0 {
		panic("motion: " + component + " needs a positive " + field)
	}
	if v == 0 {
		return fallback
	}
	return v
}

// glyph is one drawn letter and its x offset.
type glyph struct {
	span ui.Span
	x    float32
}

// letters lays out bold headline text letter by letter.
func letters(text string) (gs []glyph, w, h float32) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	head := style.Of(style.FontSize(t.Rem(1.5)), style.FontWeight(700))
	body := style.Of(style.FontSize(t.Rem(1.5)), style.FontWeight(700), style.TextColor(style.Palette.Text))
	runes := []rune(text)
	for i, r := range runes {
		prefix := ui.Span{Text: string(runes[:i]), Style: head}
		lay := ui.ShapeRichText([]ui.Span{prefix}, style.Of(), 0)
		gs = append(gs, glyph{ui.Span{Text: string(r), Style: body}, lay.Width})
	}
	full := ui.ShapeRichText([]ui.Span{{Text: text, Style: head}}, style.Of(), 0)
	return gs, full.Width, full.Height
}

// pickColor returns want unless it is unset, then fallback.
func pickColor(want, fallback style.Color) style.Color {
	if !want.IsSet() {
		return fallback
	}
	return want
}

// along is a size's extent on the marquee's axis.
func along(b ui.Size, vertical bool) float32 {
	if vertical {
		return b.Height
	}
	return b.Width
}

// marquee loops copies of content enough to fill the view.
func marquee(vertical bool, v float32, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	gap := t.Space(8)
	root := ui.Box()
	if vertical {
		root.Style(style.Overflow(style.ClipY))
	} else {
		root.Style(style.Overflow(style.ClipX))
	}
	hovered := ui.NewSignal(false)
	root.OnHover(func(in bool) { hovered.Set(in) })
	offset := ui.NewSignal(float32(0))
	cycle := ui.NewSignal(float32(0))
	copies := ui.NewSignal(2)
	// 一圈多长、要几份副本都得量了才知道：Size 自报，副本跟着份数增删。
	var one ui.Reader[ui.Size]
	root.Children(func() {
		track := ui.Row()
		if vertical {
			track = ui.Column()
		}
		track.Style(style.Gap(gap), style.AlignSelf(style.Start), style.Shrink(0)).Children(func() {
			ui.For(func() []int { return identity(copies.Get()) }, func(n int) int { return n }, func(n int) {
				b := ui.Box().Children(content)
				if n == 0 {
					one = b.Size()
				}
			})
		})
		// 位移交给绑定去跟，方向决定往哪边卷。
		switch {
		case vertical:
			track.Style(style.Y(func() float32 { return -offset.Get() }))
		case ui.Untrack(c.Direction) == ui.RightToLeft:
			track.Style(style.X(func() float32 { return offset.Get() }))
		default:
			track.Style(style.X(func() float32 { return -offset.Get() }))
		}
	})
	// 一圈多长、铺满要几份，都从量到的尺寸算出：写只在 apply，量的读数归 compute。
	view := root.Size()
	ui.Watch(func() [2]float32 {
		return [2]float32{along(one.Get(), vertical), along(view.Get(), vertical)}
	}, func(got, _ [2]float32) {
		cyc := got[0] + gap
		if cyc <= gap {
			return
		}
		cycle.Set(cyc)
		if got[1] <= 0 {
			return
		}
		if n := max(2, int(math.Ceil(float64(got[1]/cyc)))+1); n != copies.Peek() {
			copies.Set(n)
		}
	})
	// 走动逐帧推进：没量到、悬停或减动都停手，停下便不再向窗口要帧。
	move := ui.OnFrame(func(f ui.Frame) bool {
		cyc := cycle.Peek()
		if cyc <= 0 || prefersStill() {
			return false
		}
		offset.Update(func(o float32) float32 {
			return float32(math.Mod(float64(o)+float64(v)*f.Delta.Seconds(), float64(cyc)))
		})
		return true
	})
	ui.Watch(func() bool {
		return cycle.Get() > 0 && !hovered.Get() && !prefersStill()
	}, func(goOn, _ bool) {
		if goOn {
			move.Start()
		} else {
			move.Stop()
		}
	})
	return root
}
