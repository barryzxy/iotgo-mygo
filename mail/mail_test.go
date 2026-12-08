package mail

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInbox(t *testing.T) {
	selected := ""
	tt := ui.NewTester(padded(func() { Inbox([]Mail{testMail()}, &selected, InboxOptions{}) }), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Release")
	if selected != "m1" {
		t.Errorf("selected %q", selected)
	}
	cues(t, before, sound.Select)
}

func TestMailRowSwipe(t *testing.T) {
	archived := false
	tt := ui.NewTester(padded(func() { MailRow(testMail(), &archived) }), 500, 220)
	settles(t, tt)
	r, _ := tt.Find("Release")
	before := baseline()
	tt.Press(ui.Point{X: r.X + 5, Y: r.Y + 5}, 0)
	tt.MoveTo(ui.Point{X: r.X + 500, Y: r.Y + 5})
	tt.Release(ui.Point{X: r.X + 500, Y: r.Y + 5})
	tt.Advance(time.Second)
	if !archived {
		t.Error("message not archived")
	}
	cues(t, before, sound.Swipe)
}

func TestMailRowSwipeWide(t *testing.T) {
	archived := false
	tt := ui.NewTester(padded(func() { MailRow(testMail(), &archived) }), 900, 700)
	settles(t, tt)
	r, _ := tt.Find("Release")
	tt.Press(ui.Point{X: r.X + 5, Y: r.Y + 5}, 0)
	tt.MoveTo(ui.Point{X: r.X + 600, Y: r.Y + 5})
	tt.Release(ui.Point{X: r.X + 600, Y: r.Y + 5})
	tt.Advance(3 * time.Second)
	if !archived {
		t.Errorf("message not archived at rect %v", r)
	}
}

func TestComposeWindow(t *testing.T) {
	value := Compose{To: "ana@example.com", Subject: "Release", Body: "Ready"}
	sent := false
	tt := ui.NewTester(padded(func() {
		_, send := ComposeWindow(&value, ComposeWindowOptions{})
		// The window is made once, so its own change event is what reports.
		send.OnChange(func() { sent = true })
	}), 500, 400)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Send")
	if !sent {
		t.Error("send not reported")
	}
	cues(t, before, sound.Send)
}

func TestComposeWindowValidation(t *testing.T) {
	value := Compose{To: "bad", Subject: "Release", Body: "Ready"}
	sent := false
	tt := ui.NewTester(padded(func() {
		_, send := ComposeWindow(&value, ComposeWindowOptions{})
		send.OnChange(func() { sent = true })
	}), 500, 400)
	settles(t, tt)
	if err := tt.Click("Send"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if sent {
		t.Error("invalid message sent")
	}
}

func TestRecipients(t *testing.T) {
	to := []string{"ana@example.com", "ben@example.com"}
	cc, bcc := []string{}, []string{}
	tt := ui.NewTester(padded(func() { Recipients(&to, &cc, &bcc, RecipientsOptions{}) }), 600, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "ana@example.com")
	if len(to) != 1 || to[0] != "ben@example.com" {
		t.Errorf("recipients %v", to)
	}
	cues(t, before, sound.Pop)
}

func TestFolders(t *testing.T) {
	selected := "inbox"
	folders := []Folder{{ID: "inbox", Name: "Inbox", Count: 2}, {ID: "sent", Name: "Sent"}}
	tt := ui.NewTester(padded(func() { Folders(folders, &selected) }), 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Sent")
	if selected != "sent" || !tt.HasText("2") {
		t.Errorf("selected %q texts %q", selected, tt.Texts())
	}
	cues(t, before, sound.Select)
}

func TestMailLabels(t *testing.T) {
	selected := map[string]bool{}
	labels := []MailLabel{{ID: "work", Name: "Work", Color: s.Hex("#e5484d")}}
	tt := ui.NewTester(padded(func() { MailLabels(labels, &selected) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Work")
	if !selected["work"] {
		t.Errorf("labels %v", selected)
	}
	cues(t, before, sound.Toggle)
}

func TestMailThread(t *testing.T) {
	open := map[string]bool{"m2": true}
	messages := []ThreadMessage{{ID: "m1", Sender: "Ana", Body: "First", Time: "09:00"}, {ID: "m2", Sender: "Ben", Body: "Last", Time: "10:00"}}
	tt := ui.NewTester(padded(func() { MailThread(messages, &open) }), 500, 300)
	settles(t, tt)
	if tt.HasText("First") || !tt.HasText("Last") {
		t.Errorf("initial texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Ana")
	if !open["m1"] || !tt.HasText("First") {
		t.Errorf("open %v texts %q", open, tt.Texts())
	}
	cues(t, before, sound.Toggle)
}

func TestMailAttachments(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		MailAttachments([]Attachment{{Name: "notes.pdf", Size: 2048}}, MailAttachmentsOptions{})
	}), 500, 180)
	settles(t, tt)
	if !tt.HasText("notes.pdf") || !tt.HasText("2.0 KB") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSnooze(t *testing.T) {
	var at, start time.Time
	tt := ui.NewTester(padded(func() {
		c := ui.Current()
		if at.IsZero() {
			// The card is made once, so the time it was made at is kept for
			// what the choice should land on.
			start = c.Now()
			at = start
		}
		Snooze(&at, SnoozeOptions{})
	}), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Tomorrow")
	want := start.AddDate(0, 0, 1)
	if at.YearDay() != want.YearDay() || at.Hour() != 9 {
		t.Errorf("at %v want %v", at, want)
	}
	cues(t, before, sound.Select)
}

func TestSendLater(t *testing.T) {
	var at, start time.Time
	tt := ui.NewTester(padded(func() {
		c := ui.Current()
		if at.IsZero() {
			start = c.Now()
			at = start
		}
		SendLater(&at, SendLaterOptions{})
	}), 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Tomorrow morning")
	if at.Hour() != 9 || at.YearDay() != start.AddDate(0, 0, 1).YearDay() {
		t.Errorf("at %v", at)
	}
	cues(t, before, sound.Select)
}

func TestNotification(t *testing.T) {
	opened := false
	notice := Notice{ID: "n1", Text: "New reply", Time: "now"}
	tt := ui.NewTester(padded(func() { Notification(notice, &opened) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "New reply")
	if !opened {
		t.Error("notification not opened")
	}
	cues(t, before, sound.Tap)
}

func TestNotificationSettings(t *testing.T) {
	settings := []NotificationSetting{{Event: "Replies", Email: true}}
	tt := ui.NewTester(padded(func() { NotificationSettings(&settings, NotificationSettingsOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Replies Push")
	if !settings[0].Push || !settings[0].Email {
		t.Errorf("settings %+v", settings[0])
	}
	cues(t, before, sound.Toggle)
}

func TestSignature(t *testing.T) {
	text := "Ana"
	tt := ui.NewTester(padded(func() { Signature(&text, SignatureOptions{}) }), 500, 300)
	settles(t, tt)
	before := baseline()
	if err := tt.Click("Signature"); err != nil {
		t.Fatal(err)
	}
	tt.Type("!")
	tt.Frame()
	if text != "Ana!" || !tt.HasText("Ana!") {
		t.Errorf("text %q texts %q", text, tt.Texts())
	}
	cues(t, before, sound.Tick)
}

func TestOutOfOffice(t *testing.T) {
	var value AutoReply
	tt := ui.NewTester(padded(func() {
		c := ui.Current()
		if value.Start.IsZero() {
			value = AutoReply{Start: c.Now(), End: c.Now().AddDate(0, 0, 1), Message: "Away"}
		}
		OutOfOffice(&value, OutOfOfficeOptions{})
	}), 500, 350)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Out of office")
	if !value.Enabled {
		t.Error("automatic reply disabled")
	}
	cues(t, before, sound.Toggle)
}
