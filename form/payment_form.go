package form

import (
	"regexp"
	"strings"

	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var expiryPattern = regexp.MustCompile(`^(0[1-9]|1[0-2])/\d\d$`)

// Payment is the value a PaymentForm edits.
type Payment struct{ Number, Expiry, CVC, Name string }

// PaymentFormOptions tune a PaymentForm.
type PaymentFormOptions struct {
	// Name and Pay are labels; the rest tune card fields.
	Name, Pay string
	Card      input.CardNumberFieldOptions
	Expiry    input.ExpiryFieldOptions
	CVC       input.CVCFieldOptions
}

// PaymentForm takes card, expiry, CVC and name, then pays.
func PaymentForm(value *Payment, o PaymentFormOptions) (root, pay ui.Element) {
	c := ui.Current()
	if value == nil {
		panic("form: PaymentForm needs a value")
	}
	def(&o.Name, "Name on card")
	def(&o.Pay, "Pay")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(4)))
	root.Children(func() {
		edited(root, input.CardNumberField(&value.Number, o.Card))
		FormRow([]func(){
			func() { edited(root, input.ExpiryField(&value.Expiry, o.Expiry)) },
			func() { edited(root, input.CVCField(&value.CVC, o.CVC)) },
		})
		FieldGroup(o.Name, FieldGroupOptions{}, func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep value.Name in a *ui.Signal and pass it
			edited(root, ui.TextInput(&value.Name).Style(style.Width(style.Fill)))
		})
		pay = primary(o.Pay).Disabled(!payable(value))
	})
	kit.Click(pay, sound.Success, func() {
		kit.Log("PaymentForm", "pay")
	})
	return root, pay
}

// payable reports whether every card field is complete.
func payable(v *Payment) bool {
	n, cvc := digits(v.Number), digits(v.CVC)
	return len(n) >= 13 && len(n) <= 19 && expiryPattern.MatchString(v.Expiry) && len(cvc) >= 3 && len(cvc) <= 4 &&
		len(cvc) == len(v.CVC) && !blank(v.Name)
}

// digits keeps the ASCII digits of s.
func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}
