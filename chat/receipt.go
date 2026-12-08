package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Delivery is how far a message has gone.
type Delivery uint8

// Delivery states.
const (
	Sent Delivery = iota
	Delivered
	Read
	deliveryCount
)

// ReceiptOptions name the states.
type ReceiptOptions struct {
	Sent, Delivered, Read string
}

// Receipt shows sent, delivered and read checks; checks cross-fade.
func Receipt(state Delivery, o ReceiptOptions) ui.Element {
	if state >= deliveryCount {
		panic(fmt.Sprintf("chat: Receipt state %d unknown", state))
	}
	def(&o.Sent, "Sent")
	def(&o.Delivered, "Delivered")
	def(&o.Read, "Read")

	name, glyph, ink := o.Sent, "check", s.Palette.TextMuted
	switch state {
	case Delivered:
		name, glyph = o.Delivered, "check-check"
	case Read:
		name, glyph, ink = o.Read, "check-check", s.Palette.Accent
	}
	root := ui.Box().Style(s.AlignSelf(s.Start)).Role(ui.RoleStatus).Label(name).Tooltip(name)
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get))
	return root.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
}
