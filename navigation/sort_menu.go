package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SortMenuOptions tune a SortMenu.
type SortMenuOptions struct {
	Ascending, Descending string
}

// SortMenu picks a sort key and direction; the arrow turns.
func SortMenu(label string, keys []string, key *int, desc, open *bool, o SortMenuOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(keys) == 0 || key == nil || desc == nil || open == nil || !valid(*key, len(keys)) {
		panic(fmt.Sprintf("navigation: SortMenu %q needs keys, a key, a direction and open", label))
	}
	def(&o.Ascending, "Ascending")
	def(&o.Descending, "Descending")
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	sig := ptrBool(open)
	keySel := ptrInt(key)
	descSig := ptrBool(desc)
	pick := func(event string, value int) {
		sig.Set(false)
		kit.Log("SortMenu", event, "value", value)
	}
	root.Children(func() {
		hot := ui.NewSignal(false)
		trigger := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(1.5)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius),
			s.Background(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(unit(sig.Get()) + (1-unit(sig.Get()))*unit(hot.Get()))
			}),
			ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))).Expanded(sig)
		trigger.OnHover(hot.Set)
		trigger.Children(func() {
			ui.Text(func() string { return keys[keySel.Get()] }).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			turn := ui.AnimateTo(func() float32 { return unit(descSig.Get()) }, ui.Snappy)
			ui.Icon(icon.Must("arrow-up")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).
				Style(s.Rotate(func() float32 { return 180 * turn.Get() }))
		})
		popup(trigger, sig, func() {
			ui.Column().Style(s.Width(t.Space(48)), s.Gap(t.Space(0.5))).Children(func() {
				for i, k := range keys {
					kit.Click(checked(k, i == keySel.Peek(), nil).Key(i), sound.Select, func() {
						keySel.Set(i)
						pick("key", i)
					})
				}
				ui.Box().Key("rule").Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
				for i, name := range []string{o.Ascending, o.Descending} {
					kit.Click(checked(name, descSig.Peek() == (i == 1), nil).Key(fmt.Sprint("dir", i)), sound.Select, func() {
						descSig.Set(i == 1)
						pick("direction", i)
					})
				}
			})
		})
	})
	return root
}
