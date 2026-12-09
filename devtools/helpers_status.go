package devtools

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stage 是deploy environment。
type Stage int

const (
	StageDevelopment Stage = iota
	StagePreview
	StageStaging
	StageProduction
)

func stageInk(t *ui.Theme, s Stage) style.Color {
	return [...]style.Color{t.Success, t.Accent, t.Warning, t.Danger}[s]
}

func validStage(component string, s Stage) {
	if s < StageDevelopment || s > StageProduction {
		panic(fmt.Sprintf("devtools: %s stage %d is not Development to Production", component, s))
	}
}

// StepState 是 在 pipeline step stands.
type StepState int

const (
	StepPending StepState = iota
	StepRunning
	StepDone
	StepFailed
)

// stepMark 是step's icon; running spins。
func stepMark(st StepState) {
	switch st {
	case StepRunning:
		// 转圈是常驻相位：只在真有步骤在跑时建一颗，走完就没有人读它。
		spin := ui.Loop(time.Second, ui.Linear)
		glyph("loader-circle", 16).Key(st).Style(style.TextColor(style.Palette.Accent)).
			Style(style.Rotate(func() float32 { return 360 * spin.Get() }))
	case StepDone:
		kit.Arrive(glyph("circle-check", 16).Key(st).Style(style.TextColor(style.Palette.Success)), style.Transform{Scale: 0.4}, 0)
	case StepFailed:
		kit.Arrive(glyph("circle-x", 16).Key(st).Style(style.TextColor(style.Palette.Danger)), style.Transform{Scale: 0.4}, 0)
	default:
		glyph("circle-dashed", 16).Key(st).Style(style.TextColor(style.Palette.TextMuted))
	}
}

// dot 用绘制的圆点连接两段元文本。
func dot() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Box().Style(style.Width(t.Space(0.75)), style.Height(t.Space(0.75))).Style(style.NoShrink(true), style.Radius(999), style.Background(style.Palette.TextMuted.Alpha(0.6)))
}

// HealthState 是 how service 或 endpoint 是 doing.
type HealthState int

const (
	HealthUp HealthState = iota
	HealthDegraded
	HealthDown
)

func healthInk(t *ui.Theme, h HealthState) style.Color {
	return [...]style.Color{t.Success, t.Warning, t.Danger}[h]
}

func validHealth(component, label string, h HealthState) {
	if h < HealthUp || h > HealthDown {
		panic(fmt.Sprintf("devtools: %s %q state %d is not Up to Down", component, label, h))
	}
}

// Level 是log level。
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// 说明：levelInk colors level.
func levelInk(t *ui.Theme, l Level) style.Color {
	return [...]style.Color{t.TextMuted, t.Accent, t.Warning, t.Danger}[l]
}

func validLevel(component string, l Level) {
	if l < LevelDebug || l > LevelError {
		panic(fmt.Sprintf("devtools: %s level %d is not Debug to Error", component, l))
	}
}

// 说明：statusInk colors HTTP status.
func statusInk(t *ui.Theme, code int) style.Color {
	switch {
	case code >= 500:
		return t.Danger
	case code >= 400:
		return t.Warning
	case code >= 300:
		return t.Accent
	}
	return t.Success
}

// 说明：methodInk colors HTTP method.
func methodInk(t *ui.Theme, method string) style.Color {
	switch method {
	case "GET":
		return t.Accent
	case "POST":
		return t.Success
	case "DELETE":
		return t.Danger
	}
	return t.Warning
}
