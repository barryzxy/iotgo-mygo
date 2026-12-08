package learn

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlashcardOptions word the card's two sides and its hint.
type FlashcardOptions struct{ Question, Answer, Hint string }

// Flashcard flips between question and answer; cue Swipe.
//
// 翻转是两条线：一条把卡片压成一条边再转回来（turn，一次 360ms 的 Keyframes，
// 每次点击 Play 一次），另一条在卡片侧对之时换面（shown，180ms 后落定）。
// 悬停抬起与底色读这两条信号，不再按元素名存动画。
func Flashcard(front, back string, flipped *bool, o FlashcardOptions) ui.Element {
	c := ui.Current()
	if flipped == nil || strings.TrimSpace(front) == "" || strings.TrimSpace(back) == "" {
		panic(fmt.Sprintf("learn: Flashcard %q needs a front, a back and a side", front))
	}
	def(&o.Question, "Question")
	def(&o.Answer, "Answer")
	def(&o.Hint, "Click to flip")
	t := ui.Untrack(c.Theme)
	face := ptrBool(flipped)
	// The shown side turns over once the card is edge-on.
	shown := ui.NewSignal(face.Peek())
	frames := []ui.Keyframe{{Value: 1}, {At: 180 * time.Millisecond, Value: 0, Ease: ui.EaseIn},
		{At: 360 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}
	turn := ui.Keyframes(frames)
	// 中途再点一次时，上一次还没到点的换面必须撤掉，否则被跳过的那面会在
	// 新的翻转还没侧对卡片时冒出来。
	var cancel func()
	ink := func() s.Color {
		if shown.Get() {
			return t.Success
		}
		return t.Accent
	}
	b := ui.ButtonBase().Label(front).Style(s.Width(s.Fill), s.MinHeight(t.Space(48)), s.Radius(t.Radius*1.5)).Checked(face.Get)
	bHot := kit.
		Hover(b)

	hover := ui.AnimateTo(func() float32 { return unit(bHot.Get()) }, ui.Snappy)
	b.Style(s.ScaleX(func() float32 { return max(0.03, turn.Get()) }), s.ScaleY(1)).Style(s.Y(func() float32 { return -t.Space(1) * hover.Get() }))
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(ink().Alpha(0.06), unit(shown.Get())) }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink(), 0.5*unit(shown.Get())+0.3*hover.Get()) }, ui.Snappy).Get)).Style(s.Shadow(func() s.BoxShadow {
		return s.BoxShadow{X: 0, Y: 1 + 3*hover.Get(), Blur: 3 + 6*hover.Get(), Spread: 0, Color: t.Text.Alpha(0.06 + 0.05*hover.Get())}
	}))
	b.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(t.Space(4)), s.Gap(t.Space(3))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(ui.AnimateColorTo(ink, ui.Snappy).Get)).Children(func() {
				ui.Show(func() bool { return !shown.Get() }, func() {
					glyph("circle-help", 14)
				}, func() {
					glyph("lightbulb", 14)
				})
				ui.Text(func() string {
					if shown.Get() {
						return o.Answer
					}
					return o.Question
				}).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
			})
			ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(func() string {
					if shown.Get() {
						return back
					}
					return front
				}).Style(s.FontSize(t.Rem(1.15)), s.FontWeight(s.Bold), s.TextAlign(s.Center), s.Width(s.Fill))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
				glyph("repeat", 12)
				ui.Text(o.Hint).Style(s.FontSize(t.Rem(0.68)), s.MinWidth(0), s.SingleLine(true))
			})
		})
	})
	b.OnClick(func() {
		want := !face.Peek()
		face.Set(want)
		turn.Play(frames)
		if cancel != nil {
			cancel()
			cancel = nil
		}
		// 转过去的一面等卡片侧对时再换；系统要求少动效时直接换。
		if c.Preferences().ReduceMotion {
			shown.Set(want)
		} else {
			cancel = c.After(180*time.Millisecond, func() { shown.Set(want) })
		}
		sound.Play(sound.Swipe)
		kit.Log("Flashcard", "flipped", "answer", want)
	})
	return b
}
