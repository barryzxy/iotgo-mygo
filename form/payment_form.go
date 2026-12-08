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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(4)))
	number, expiry, cvc, name := ptrString(&value.Number), ptrString(&value.Expiry), ptrString(&value.CVC), ptrString(&value.Name)
	root.Children(func() {
		// The card fields write the caller's pointers through their own signals,
		// so each change is copied into ours, which Pay reads.
		input.CardNumberField(&value.Number, o.Card).OnChange(mirror(number, &value.Number))
		FormRow([]func(){
			func() { input.ExpiryField(&value.Expiry, o.Expiry).OnChange(mirror(expiry, &value.Expiry)) },
			func() { input.CVCField(&value.CVC, o.CVC).OnChange(mirror(cvc, &value.CVC)) },
		})
		FieldGroup(o.Name, FieldGroupOptions{}, func() {
			ui.TextInput(name).Style(style.Width(style.Fill))
		})
		pay = primary(o.Pay).Disabled(func() bool {
			return !payable(number.Get(), expiry.Get(), cvc.Get(), name.Get())
		})
	})
	kit.Click(pay, sound.Success, func() {
		kit.Log("PaymentForm", "pay")
	})
	return root, pay
}

// payable reports whether every card field is complete.
func payable(number, expiry, cvc, name string) bool {
	n, code := digits(number), digits(cvc)
	return len(n) >= 13 && len(n) <= 19 && expiryPattern.MatchString(expiry) && len(code) >= 3 && len(code) <= 4 &&
		len(code) == len(cvc) && !blank(name)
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
