package account

import (
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestSignIn(t *testing.T) {
	value := Credentials{Email: "ana@example.com", Password: "password"}
	action := ""
	sent := false
	tt := ui.NewTester(padded(func() {
		_, submit := SignIn(&value, []string{"Google"}, &action, SignInOptions{})
		submit.OnChange(func() { sent = true })
	}), 500, 450)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Sign in")
	if action != "signin" || !sent {
		t.Errorf("action %q sent %v", action, sent)
	}
	cues(t, before, sound.Tap)
}

func TestSignInError(t *testing.T) {
	value := Credentials{}
	action := ""
	message := ui.NewSignal("")
	tt := ui.NewTester(padded(func() {
		SignIn(&value, nil, &action, SignInOptions{ErrorSignal: message})
	}), 500, 400)
	settles(t, tt)
	before := baseline()
	message.Set("Invalid credentials")
	tt.Frame()
	if !tt.HasText("Invalid credentials") {
		t.Errorf("texts %q", tt.Texts())
	}
	cues(t, before, sound.Error)
}

func TestSignUp(t *testing.T) {
	value := SignUpValue{Name: "Ana", Email: "ana@example.com", Password: "password", Terms: true}
	sent := false
	tt := ui.NewTester(padded(func() {
		_, submit := SignUp(&value, SignUpOptions{})
		submit.OnChange(func() { sent = true })
	}), 500, 400)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Create account")
	if !sent {
		t.Error("sign up not reported")
	}
	cues(t, before, sound.Success)
}

func TestForgotPassword(t *testing.T) {
	email, sent := "ana@example.com", false
	tt := ui.NewTester(padded(func() {
		_, send := ForgotPassword(&email, ForgotPasswordOptions{})
		send.OnChange(func() { sent = true })
	}), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Send link")
	if !sent {
		t.Error("link not sent")
	}
	cues(t, before, sound.Send)
}

func TestResetPassword(t *testing.T) {
	value := ResetValue{Password: "Password1!", Confirm: "Password1!"}
	sent := false
	tt := ui.NewTester(padded(func() {
		_, submit := ResetPassword(&value, ResetPasswordOptions{})
		submit.OnChange(func() { sent = true })
	}), 500, 350)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Reset password")
	if !sent || !tt.HasText("Strong") {
		t.Errorf("sent %v texts %q", sent, tt.Texts())
	}
	cues(t, before, sound.Success)
}

func TestProviders(t *testing.T) {
	chosen := ""
	tt := ui.NewTester(padded(func() { Providers([]string{"Google"}, &chosen, ProvidersOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Google")
	if chosen != "Google" {
		t.Errorf("chosen %q", chosen)
	}
	cues(t, before, sound.Tap)
}

func TestMagicLink(t *testing.T) {
	resent := 0
	tt := ui.NewTester(padded(func() { MagicLink("ana@example.com", &resent, MagicLinkOptions{}) }), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Resend")
	if resent != 1 {
		t.Errorf("resent %d", resent)
	}
	cues(t, before, sound.Send)
}

func TestTwoFactor(t *testing.T) {
	code, resent, verified, reported := "123456", 0, false, false
	tt := ui.NewTester(padded(func() {
		_, verify := TwoFactor(&code, &resent, &verified, TwoFactorOptions{})
		verify.OnChange(func() { reported = true })
	}), 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Verify")
	if !verified || !reported {
		t.Errorf("verified %v reported %v", verified, reported)
	}
	cues(t, before, sound.Success)
}

func TestBackupCodes(t *testing.T) {
	copied := -1
	tt := ui.NewTester(padded(func() { BackupCodes([]string{"ABCD-1234"}, &copied, BackupCodesOptions{}) }), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "ABCD-1234")
	if copied != 0 || tt.Clipboard() != "ABCD-1234" {
		t.Errorf("copied %d clipboard %q", copied, tt.Clipboard())
	}
	cues(t, before, sound.Pop)
}

func TestPasskey(t *testing.T) {
	added := false
	tt := ui.NewTester(padded(func() { Passkey(&added, PasskeyOptions{}) }), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Add passkey")
	if !added {
		t.Error("passkey not added")
	}
	cues(t, before, sound.Success)
}

// 添加后原先只写宿主值：按钮文字与禁用态不换；外写要能复原，且不冒充用户的 OnChange。
func TestPasskeyFollowsAdded(t *testing.T) {
	added, seen, changed := false, false, 0
	o := PasskeyOptions{Add: "Register", Added: "Registered"}
	tt := ui.NewTester(padded(func() {
		Passkey(&added, o).OnChange(func() { changed++; seen = added })
	}), 500, 300)
	want := func(on bool, notifications int) {
		t.Helper()
		settles(t, tt)
		label, old := o.Add, o.Added
		if on {
			label, old = old, label
		}
		info, ok := tt.AccessByRole(ui.RoleButton, label)
		// HasText 是子串匹配，Register 也会命中 Registered；这里检查旧按钮是否真的退场。
		texts := tt.Texts()
		if added != on || !slices.Contains(texts, label) || slices.Contains(texts, old) || !ok || info.Disabled != on || changed != notifications {
			t.Errorf("added=%v texts=%q Disabled=%v 存在=%v 通知=%d，期望 %v/%d", added, tt.Texts(), info.Disabled, ok, changed, on, notifications)
		}
	}
	click(t, tt, o.Add)
	want(true, 1)
	if !seen {
		t.Error("通知读到添加前的宿主值")
	}
	if _, ok := tt.Find(o.Added); ok {
		click(t, tt, o.Added)
		want(true, 1)
	}
	added = false
	want(false, 1)
	added = true
	want(true, 1)
	added = false
	want(false, 1)
	click(t, tt, o.Add)
	want(true, 2)
	if got := tt.Untracked(); len(got) != 0 {
		t.Errorf("未跟踪读数: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Errorf("无信号效应: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Errorf("越界信号写入: %v", got)
	}
}

func TestSessions(t *testing.T) {
	sessions := []Session{{ID: "s1", Device: "Laptop", Last: "now"}}
	tt := ui.NewTester(padded(func() { Sessions(&sessions, SessionsOptions{}) }), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Sign out Laptop")
	settles(t, tt)
	if len(sessions) != 0 || !tt.HasText("No other sessions") {
		t.Errorf("sessions %v texts %q", sessions, tt.Texts())
	}
	cues(t, before, sound.Close)
}

func TestDevicesList(t *testing.T) {
	devices := []Device{{ID: "d1", Name: "Laptop", Last: "now"}}
	tt := ui.NewTester(padded(func() { DevicesList(&devices, DevicesListOptions{}) }), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Remove Laptop")
	if len(devices) != 0 {
		t.Errorf("devices %v", devices)
	}
	cues(t, before, sound.Delete)
}

func TestProfileSettings(t *testing.T) {
	profile, saved := Profile{Name: "Ana", Handle: "@ana"}, false
	tt := ui.NewTester(padded(func() {
		_, save := ProfileSettings(&profile, ProfileSettingsOptions{})
		save.OnChange(func() { saved = true })
	}), 500, 400)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Save")
	if !saved {
		t.Error("profile not saved")
	}
	cues(t, before, sound.Success)
}

func TestAvatarEditor(t *testing.T) {
	var image ui.ImageSource = ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2)))
	change := false
	tt := ui.NewTester(padded(func() { AvatarEditor(&image, &change, AvatarEditorOptions{}) }), 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Remove")
	if image != nil {
		t.Error("avatar not removed")
	}
	cues(t, before, sound.Pop)
}

func TestChangeEmail(t *testing.T) {
	email, sent := "ana@example.com", false
	tt := ui.NewTester(padded(func() {
		_, verify := ChangeEmail(&email, ChangeEmailOptions{})
		verify.OnChange(func() { sent = true })
	}), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Verify")
	if !sent {
		t.Error("verification not sent")
	}
	cues(t, before, sound.Send)
}

func TestChangePassword(t *testing.T) {
	value := PasswordChange{Current: "oldpassword", New: "newpassword"}
	sent := false
	tt := ui.NewTester(padded(func() {
		_, submit := ChangePassword(&value, ChangePasswordOptions{})
		submit.OnChange(func() { sent = true })
	}), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Update password")
	if !sent {
		t.Error("password not changed")
	}
	cues(t, before, sound.Success)
}

func TestSecurityScore(t *testing.T) {
	steps := []SecurityStep{{Title: "Add passkey"}}
	tt := ui.NewTester(padded(func() { SecurityScore(80, steps, SecurityScoreOptions{}) }), 500, 250)
	settles(t, tt)
	if !tt.HasText("80") || !tt.HasText("Add passkey") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestAPIKeys(t *testing.T) {
	keys := []APIKey{{ID: "k1", Name: "CI", Prefix: "ck_", Secret: "secret"}}
	tt := ui.NewTester(padded(func() { APIKeys(&keys, APIKeysOptions{}) }), 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Copy CI")
	if tt.Clipboard() != "secret" || strings.Contains(strings.Join(tt.Texts(), "\n"), "secret") {
		t.Errorf("clipboard or texts leaked: %q", tt.Texts())
	}
	click(t, tt, "Revoke CI")
	if !keys[0].Revoked {
		t.Error("key not revoked")
	}
	cues(t, before, sound.Pop, sound.Delete)
}

func TestPlanCard(t *testing.T) {
	change := false
	plan := Plan{Name: "Pro", Price: "$10", Features: []string{"All"}}
	cur := ui.NewSignal(true)
	tt := ui.NewTester(padded(func() { PlanCard(plan, cur, &change, PlanCardOptions{}) }), 500, 350)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Change plan")
	if !change || !tt.HasText("Current plan") {
		t.Errorf("change %v texts %q", change, tt.Texts())
	}
	cues(t, before, sound.Tap)
}

func TestUsage(t *testing.T) {
	resources := []Resource{{Name: "Storage", Unit: "GB", Used: 8, Limit: 10}}
	tt := ui.NewTester(padded(func() { Usage(resources, UsageOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("8 of 10 GB") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestInvoiceList(t *testing.T) {
	downloaded := ""
	invoices := []Invoice{{ID: "i1", Number: "INV-1", Date: "Oct 1", Amount: "$10", URL: "https://example.test/i"}}
	tt := ui.NewTester(padded(func() { InvoiceList(invoices, &downloaded, InvoiceListOptions{}) }), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Download INV-1")
	if downloaded != "i1" {
		t.Errorf("downloaded %q", downloaded)
	}
	cues(t, before, sound.Tap)
}

// A form filled by hand must enable its submit: 1.0's bindings read signals
// only, so a gate reading the host's plain fields stayed as it was built.
func TestFormsFollowTyping(t *testing.T) {
	creds := Credentials{}
	action := ""
	sent := false
	tt := ui.NewTester(padded(func() {
		_, submit := SignIn(&creds, nil, &action, SignInOptions{})
		submit.OnChange(func() { sent = true })
	}), 500, 450)
	settles(t, tt)
	click(t, tt, "Email")
	tt.Type("ana@example.com")
	click(t, tt, "Password")
	tt.Type("password")
	settles(t, tt)
	click(t, tt, "Sign in")
	if action != "signin" || !sent {
		t.Fatalf("action %q sent %v value %+v", action, sent, creds)
	}

	signup := SignUpValue{}
	created := false
	tt = ui.NewTester(padded(func() {
		_, submit := SignUp(&signup, SignUpOptions{})
		submit.OnChange(func() { created = true })
	}), 500, 430)
	settles(t, tt)
	click(t, tt, "Name")
	tt.Type("Ana")
	click(t, tt, "Email")
	tt.Type("ana@example.com")
	click(t, tt, "Password")
	tt.Type("password")
	click(t, tt, "Accept terms")
	settles(t, tt)
	click(t, tt, "Create account")
	if !created || !signup.Terms {
		t.Errorf("created %v value %+v", created, signup)
	}
}

// The strength meter and the mismatch note follow the confirmation as it is
// typed: both used to be read once, at assembly.
func TestResetPasswordStrengthFollowsTyping(t *testing.T) {
	value := ResetValue{}
	tt := ui.NewTester(padded(func() { ResetPassword(&value, ResetPasswordOptions{}) }), 500, 380)
	settles(t, tt)
	if !exact(tt, "Weak") {
		t.Fatalf("start: %q", tt.Texts())
	}
	click(t, tt, "New password")
	tt.Type("Password1!")
	settles(t, tt)
	if !exact(tt, "Strong") {
		t.Fatalf("typed: %q", tt.Texts())
	}
	click(t, tt, "Confirm password")
	tt.Type("Password")
	settles(t, tt)
	if !exact(tt, "Passwords do not match") {
		t.Fatalf("mismatch: %q", tt.Texts())
	}
	tt.Type("1!")
	settles(t, tt)
	if exact(tt, "Passwords do not match") {
		t.Fatalf("still mismatched: %q", tt.Texts())
	}
	click(t, tt, "Reset password")
	if value.Password != "Password1!" || value.Confirm != "Password1!" {
		t.Errorf("value %+v", value)
	}
}

// The sent note goes away when the address is edited again.
func TestChangeEmailNoteClearsOnEdit(t *testing.T) {
	email := ""
	tt := ui.NewTester(padded(func() { ChangeEmail(&email, ChangeEmailOptions{}) }), 500, 300)
	settles(t, tt)
	click(t, tt, "New email")
	tt.Type("ana@example.com")
	settles(t, tt)
	click(t, tt, "Verify")
	settles(t, tt)
	if !exact(tt, "We sent a confirmation link to ana@example.com.") {
		t.Fatalf("sent: %q", tt.Texts())
	}
	click(t, tt, "New email")
	tt.Type("x")
	settles(t, tt)
	if exact(tt, "We sent a confirmation link to ana@example.com.") {
		t.Errorf("note stayed: %q", tt.Texts())
	}
}

// A typed six-digit code verifies, and resend counts once.
func TestTwoFactorVerifiesTypedCode(t *testing.T) {
	code := ""
	resent := 0
	verified := false
	tt := ui.NewTester(padded(func() { TwoFactor(&code, &resent, &verified, TwoFactorOptions{}) }), 500, 320)
	settles(t, tt)
	click(t, tt, "Six-digit code")
	tt.Type("123456")
	settles(t, tt)
	click(t, tt, "Verify")
	settles(t, tt)
	if !verified || !exact(tt, "Verified") {
		t.Fatalf("verified %v, texts %q", verified, tt.Texts())
	}
	click(t, tt, "Resend")
	if resent != 1 {
		t.Errorf("resent %d", resent)
	}
}
