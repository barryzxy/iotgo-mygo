package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/hotkey"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// textBase returns the shared text-button geometry.
//
// The face keeps a border's one DIP even where the variant paints none: a
// field and a drop-down draw that DIP, and without it the three land on
// different lines in the same toolbar row.
//
// The AlignSelf is load-bearing, not the default: MyGo stretches children
// across a container that left AlignItems unset, so without it a button in a
// plain column comes out a bar. A host wanting it elsewhere chains AlignSelf
// onto the face, which outvotes this claim - that is the host's say,
// and Full is how a face crosses its host.
func textBase(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return kit.Press(ui.ButtonBase().Label(label).Style(style.AlignSelf(style.Start), style.Gap(t.Space(1.5)), style.Padding(theme.ControlPadY(), theme.ControlPadX()), style.MinHeight(theme.ControlMinHeight()), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Transparent)))
}

// unit converts a boolean to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// surface animates background through idle, hover, and pressed.
func surface(idle, hover, press style.Color) style.Attr {
	return style.Of(
		style.Background(idle),
		style.Hover(style.Background(hover)),
		style.Pressed(style.Background(press)),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}),
	)
}

// ink animates text color through idle, hover, and pressed.
func ink(idle, hover, press style.Color) style.Attr {
	return style.Of(
		style.TextColor(idle),
		style.Hover(style.TextColor(hover)),
		style.Pressed(style.TextColor(press)),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}),
	)
}

// borderInk animates border color through idle, hover, and pressed.
func borderInk(idle, hover, press style.Color) style.Attr {
	return style.Of(
		style.BorderColor(idle),
		style.Hover(style.BorderColor(hover)),
		style.Pressed(style.BorderColor(press)),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}),
	)
}

// spin draws the rotating loader of a busy button.
func spin() {
	loop := ui.Loop(time.Second, ui.Linear)
	ui.Icon(icon.Must("loader-circle")).Style(
		style.Width(theme.IconSizePx),
		style.Height(theme.IconSizePx),
		style.Rotate(func() float32 { return loop.Get() * 360 }),
	)
}

// faceInk is the keycap ink for the badge sitting inside the button's face.
// A filled face takes the face's own foreground, because the theme's muted
// ink would sink into it; a light or transparent face keeps the muted default.
// readBool collapses a BoolValue for one frame of UI.
func readBool(v any) bool {
	if v == nil {
		return false
	}
	switch x := any(v).(type) {
	case bool:
		return x
	case func() bool:
		return x()
	case *ui.Signal[bool]:
		return x.Get()
	case *ui.Memo[bool]:
		return x.Get()
	}
	return false
}

// readString samples a StringValue: a literal, or a function or signal a
// rebind changes without the button being made anew.
func readString(v any) string {
	if v == nil {
		return ""
	}
	switch x := any(v).(type) {
	case string:
		return x
	case func() string:
		return x()
	case *ui.Signal[string]:
		return x.Get()
	case *ui.Memo[string]:
		return x.Get()
	}
	return ""
}

// readFloat samples a FloatValue.
func readFloat(v any) float64 {
	if v == nil {
		return 0
	}
	switch x := any(v).(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case func() float64:
		return x()
	case *ui.Signal[float64]:
		return x.Get()
	case *ui.Memo[float64]:
		return x.Get()
	case *ui.Signal[int]:
		return float64(x.Get())
	}
	return 0
}

// ptrBool mirrors host *bool in a signal: the component owns the click, the
// host owns the field. It also follows the host's own writes each frame, so a
// field set from elsewhere reaches the button already on screen - a 1.0 view
// is assembled once.
//
// Polling and write-back are kit.MirrorPtr; this wrapper keeps the nil check
// and the panic that names the package.
func ptrBool(ptr *bool) *ui.Signal[bool] {
	if ptr == nil {
		panic("button: nil bool state")
	}
	return kit.MirrorPtr(ptr)
}

// togglePtr flips the signal and the field in the same breath. kit.MirrorPtr
// also writes back, but only on its next tick: code running inside the click
// must read the new value from *ptr at once.
func togglePtr(sig *ui.Signal[bool], ptr *bool) {
	sig.Set(!sig.Get())
	*ptr = sig.Get()
}

// chordFloat 在揭示态通过 Show 挂上 AttachTo；anchor 须已挂载，不能放在 OnFrame。
func chordFloat(anchor ui.Element, keys func() string, literal bool, p hotkey.Options) {
	ui.Show(func() bool {
		return hotkey.Kind(keys()) == hotkey.ShapeChord && hotkey.Revealed()
	}, func() {
		if literal {
			// 字面键串不会变：浮层画一次就够，不给这层加一条永远不再跑的 Effect。
			hotkey.Float(anchor, keys(), p)
			return
		}
		ui.Dynamic(func() { hotkey.Float(anchor, keys(), p) })
	})
}

func faceInk(t *ui.Theme, v ButtonVariant) style.Color {
	switch v {
	case ButtonSolid, ButtonDestructive:
		return t.AccentText.Alpha(0.78)
	case ButtonSoft:
		return t.Accent.Alpha(0.78)
	}
	return style.Color{}
}
