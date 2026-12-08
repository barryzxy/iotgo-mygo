package home

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GarageOptions word the door; OpenDoor and CloseDoor take the name.
type GarageOptions struct{ Open, Closed, Opening, Closing, OpenDoor, CloseDoor string }

// Garage opens and closes a garage door; cue Toggle.
func Garage(name string, open *bool, o GarageOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || open == nil {
		panic(fmt.Sprintf("home: Garage %q needs an open state", name))
	}
	def(&o.Open, "Open")
	def(&o.Closed, "Closed")
	def(&o.Opening, "Opening…")
	def(&o.Closing, "Closing…")
	def(&o.OpenDoor, "Open %s")
	def(&o.CloseDoor, "Close %s")
	t := ui.Untrack(c.Theme)
	openSig := ptr(open)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		door := ui.Box().Style(s.Width(t.Space(40)), s.Height(t.Space(28))).Style(s.NoShrink(true))
		k := ui.AnimateTo(func() float32 { return unit(openSig.Get()) }, ui.Animation{Duration: 1800 * time.Millisecond, Ease: ui.EaseInOut})
		door.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			roof := t.Space(5)
			var house ui.Path
			house.MoveTo(r.X, r.Y+roof).LineTo(r.X+r.W/2, r.Y).LineTo(r.X+r.W, r.Y+roof).LineTo(r.X+r.W, r.Y+r.H).
				LineTo(r.X, r.Y+r.H).Close()
			p.FillPath(&house, s.Palette.SurfaceHover)
			bay := ui.Rect{X: r.X + r.W*0.15, Y: r.Y + roof + t.Space(3), W: r.W * 0.7, H: r.H - roof - t.Space(3)}
			p.Fill(bay, s.Palette.Text.Alpha(0.75), 0)
			drop := bay.H * (1 - k.Get())
			const panels = 4
			for i := 0; i < panels; i++ {
				ph := drop / panels
				y := bay.Y + float32(i)*ph
				p.Fill(ui.Rect{X: bay.X, Y: y, W: bay.W, H: max(0, ph-t.Space(0.5))}, t.Background.Mix(t.Border, 0.5), 0)
			}
		}))
		ui.Column().Style(s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				kv := k.Get()
				ov := unit(openSig.Get())
				mv := kv > 0.01 && kv < 0.99 && (kv < ov-0.005 || kv > ov+0.005)
				switch {
				case mv && openSig.Get():
					return o.Opening
				case mv:
					return o.Closing
				case openSig.Get():
					return o.Open
				default:
					return o.Closed
				}
			}).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold),
				s.TextColor(func() s.Color {
					kv := k.Peek()
					ov := unit(openSig.Peek())
					mv := kv > 0.01 && kv < 0.99 && (kv < ov-0.005 || kv > ov+0.005)
					if mv || openSig.Peek() {
						return s.Palette.Warning
					}
					return s.Palette.Success
				}), s.NoShrink(true))
		})
		b := kit.Press(ui.ButtonBase().Style(
			s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true),
		)).Key("door")
		b.Label(func() string {
			if openSig.Get() {
				return fmt.Sprintf(o.CloseDoor, name)
			}
			return fmt.Sprintf(o.OpenDoor, name)
		})
		hover := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return t.Accent.Mix(t.Text, 0.12*unit(hover.Get()))
		}, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
		b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Icon(func() *ui.SVG {
					if openSig.Get() {
						return icon.Must("chevron-down")
					}
					return icon.Must("chevron-up")
				}).Style(s.Width(16), s.Height(16), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
				ui.Text(func() string {
					if openSig.Get() {
						return fmt.Sprintf(o.CloseDoor, name)
					}
					return fmt.Sprintf(o.OpenDoor, name)
				}).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
			})
		})
		b.OnClick(func() {
			openSig.Set(!openSig.Get())
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("Garage", "door", "open", openSig.Get())
		})
	})
	return root
}
