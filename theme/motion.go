// motion.go 把动效 token 变成可直接交给 AnimateTo/AnimateColor 的 ui.Animation。
//
// 组件按「这是哪一类变化」取参数，而不是各自挑毫秒数与贝塞尔曲线。
// 减少动效（Preferences.ReduceMotion）由 MyGo 自己处理：移动的东西直接到位，
// 只改透明度/颜色的（NonMotion）仍然淡入淡出。因此这里不额外读用户偏好，
// 只要别用 Painter 自己数帧来绕开它。
package theme

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Anim 返回某类几何变化（位置、尺寸、缩放）的动画参数。
func Anim(kind MotionKind) ui.Animation {
	m := Motion()
	return ui.Animation{Duration: durationOf(m, kind), Ease: easeOf(m, kind, false)}
}

// Fade 像 Anim，但声明被动画的值不动任何东西（透明度、颜色、模糊）：
// 桌面要求减少动效时它仍然淡入淡出。位置、尺寸、缩放不要用 Fade。
func Fade(kind MotionKind) ui.Animation {
	a := Anim(kind)
	a.NonMotion = true
	return a
}

// Out 是离开动画：比进入更短、先慢后快，让人不必等它走完。
func Out(kind MotionKind) ui.Animation {
	m := Motion()
	d := durationOf(m, kind)
	if d > instant {
		// 按毫秒取整，避免 1ns 的 instant 被乘成几 ns。
		d = max(time.Millisecond, (d * 7 / 10).Truncate(time.Millisecond))
	}
	return ui.Animation{Duration: d, Ease: easeOf(m, kind, true)}
}

// FadeOut 是 Out 的非移动版本，与 Fade 同理。
func FadeOut(kind MotionKind) ui.Animation {
	a := Out(kind)
	a.NonMotion = true
	return a
}

// Instant 返回「立刻到位」的动画参数：减少动效或无动画的降级路径用它，
// 比传 0 更安全（0 会让 MyGo 用默认的 500ms 弹簧）。
func Instant() ui.Animation {
	return ui.Animation{Duration: instant, Ease: Motion().Ease}
}

func durationOf(m MotionTokens, kind MotionKind) time.Duration {
	switch kind {
	case MotionReveal:
		return m.Reveal
	case MotionShift:
		return m.Shift
	case MotionRoll:
		return m.Roll
	case MotionPage:
		return m.Page
	case MotionPopup:
		return m.Popup
	case MotionDialog:
		return m.Dialog
	case MotionDrawer:
		return m.Drawer
	case MotionResize:
		return m.Resize
	default:
		return m.State
	}
}

func easeOf(m MotionTokens, kind MotionKind, exit bool) ui.Easing {
	if exit {
		return m.EaseExit
	}
	switch kind {
	case MotionReveal, MotionShift, MotionPage, MotionDialog:
		return m.EaseTravel
	case MotionPopup, MotionDrawer:
		return m.EaseDrawer
	case MotionResize:
		return m.EaseResize
	default:
		return m.Ease
	}
}
