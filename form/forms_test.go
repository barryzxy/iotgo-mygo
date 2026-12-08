package form

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/input"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestContactForm(t *testing.T) {
	var v Contact
	before := baseline()
	tt := ui.NewTester(func() {
		ContactForm(&v, ContactFormOptions{})
	}, 400, 500)
	click(t, tt, "Send")
	typeInto(t, tt, "Name", "Ada")
	typeInto(t, tt, "Email", "ada")
	if tt.HasText("Enter a valid email address.") {
		t.Error("error shown while typing")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	find(t, tt, "Enter a valid email address.")
	typeInto(t, tt, "Email", "@example.com")
	if tt.HasText("Enter a valid email address.") {
		t.Error("error stayed after the fix")
	}
	typeInto(t, tt, "Message", "Hello")
	click(t, tt, "Send")
	if v != (Contact{"Ada", "ada@example.com", "Hello"}) {
		t.Fatalf("value %+v", v)
	}
	cues(t, before, sound.Send)
	panics(t, "nil value", func() { render(func() { ContactForm(nil, ContactFormOptions{}) }) })
}

func TestLoginBox(t *testing.T) {
	var v Login
	before := baseline()
	tt := ui.NewTester(func() {
		LoginBox(&v, LoginBoxOptions{})
	}, 400, 500)
	settles(t, tt, "LoginBox")
	click(t, tt, "Sign in")
	typeInto(t, tt, "Email", "ada@example.com")
	typeInto(t, tt, "Password", "secret")
	click(t, tt, "Remember me")
	click(t, tt, "Sign in")
	if !v.Remember || v.Password != "secret" {
		t.Fatalf("value %+v", v)
	}
	if tt.HasText("secret") {
		t.Error("password shown in clear")
	}
	cues(t, before, sound.Toggle, sound.Tap)
}

// TestLoginBoxShowsTheHostError 报出宿主带进来的失败：视图只装配一次，
// 错误随装配进来，就当场显示并报一声。
func TestLoginBoxShowsTheHostError(t *testing.T) {
	var v Login
	before := baseline()
	tt := ui.NewTester(func() {
		LoginBox(&v, LoginBoxOptions{Error: "Wrong password."})
	}, 400, 500)
	settles(t, tt, "LoginBox error")
	find(t, tt, "Wrong password.")
	cues(t, before, sound.Error)
}

func TestFeedbackForm(t *testing.T) {
	var v Feedback
	before := baseline()
	tt := ui.NewTester(func() {
		FeedbackForm(&v, FeedbackFormOptions{})
	}, 400, 400)
	click(t, tt, "Send feedback")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	typeInto(t, tt, "Comment", "Nice")
	click(t, tt, "Send feedback")
	if v.Rating != 2 || v.Comment != "Nice" {
		t.Fatalf("value %+v", v)
	}
	cues(t, before, sound.Select, sound.Select, sound.Send)
}

func TestNewsletterForm(t *testing.T) {
	var email string
	before := baseline()
	tt := ui.NewTester(func() {
		NewsletterForm(&email, NewsletterFormOptions{})
	}, 400, 120)
	typeInto(t, tt, "Email", "ada")
	click(t, tt, "Subscribe")
	if !tt.HasText("Subscribe") {
		t.Fatal("bad address subscribed")
	}
	typeInto(t, tt, "Email", "@example.com")
	click(t, tt, "Subscribe")
	settles(t, tt, "NewsletterForm")
	if tt.HasText("Subscribe") {
		t.Errorf("form still up after subscribing: %q", tt.Texts())
	}
	find(t, tt, "You're subscribed.")
	cues(t, before, sound.Success)
}

func TestPaymentForm(t *testing.T) {
	var v Payment
	tt := ui.NewTester(func() {
		PaymentForm(&v, PaymentFormOptions{})
	}, 600, 500)
	for _, s := range []string{"4242424242424242", "1230", "123"} {
		tt.Key(0, ui.KeyTab)
		tt.Type(s)
	}
	tt.Frame()
	// Typing the card cues itself, so the baseline is taken once it is in: what
	// the buttons add after is what this checks.
	before := baseline()
	click(t, tt, "Pay")
	// No name on the card yet: the payment button stays off.
	cues(t, before)
	typeInto(t, tt, "Name on card", "Ada Lovelace")
	before = baseline()
	click(t, tt, "Pay")
	cues(t, before, sound.Success)
}

func TestPayable(t *testing.T) {
	good := Payment{"4242 4242 4242 4242", "12/30", "123", "Ada"}
	if !payable(good.Number, good.Expiry, good.CVC, good.Name) {
		t.Fatal("good card refused")
	}
	for _, bad := range []Payment{
		{"4242 4242 4242", "12/30", "123", "Ada"},
		{"4242 4242 4242 4242", "13/30", "123", "Ada"},
		{"4242 4242 4242 4242", "12/30", "12a", "Ada"},
		{"4242 4242 4242 4242", "12/30", "12345", "Ada"},
		{"4242 4242 4242 4242", "12/30", "123", " "},
	} {
		if payable(bad.Number, bad.Expiry, bad.CVC, bad.Name) {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestPaymentFormCopy(t *testing.T) {
	var v Payment
	tt := ui.NewTester(func() {
		PaymentForm(&v, PaymentFormOptions{Card: input.CardNumberFieldOptions{Label: "Kortnummer"},
			Expiry: input.ExpiryFieldOptions{Label: "Utgång"}, CVC: input.CVCFieldOptions{Label: "Kod"}})
	}, 600, 500)
	for _, s := range []string{"Kortnummer", "Utgång", "Kod"} {
		find(t, tt, s)
	}
}
