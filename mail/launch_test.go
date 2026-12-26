package mail

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// exact reports a text shown verbatim, not as a substring.
func exact(tt *ui.Tester, s string) bool { return slices.Contains(tt.Texts(), s) }

func panics(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	ui.Render(view, 600, 600, 1)
}

// swapUnderPress presses name, reorders the data, then releases there.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("%q missing", name)
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	at := ui.Point{X: x, Y: y}
	tt.Press(at, 0)
	reorder()
	tt.Frame()
	tt.Release(at)
	tt.Frame()
}

func twoMails() []Mail {
	a := Mail{ID: "a", Sender: "Maya Chen", Subject: "Launch", Time: "9:42", Unread: true}
	b := Mail{ID: "b", Sender: "Daniel Okafor", Subject: "Crash fix", Time: "9:10"}
	return []Mail{a, b}
}

func TestInboxIdentityAndEmpty(t *testing.T) {
	mails, selected := twoMails(), ""
	tt := uitest.Open(t, padded(func() { Inbox(mails, &selected, InboxOptions{}) }), 500, 400)
	settles(t, tt)
	if !exact(tt, "1 unread") {
		t.Errorf("texts %q", tt.Texts())
	}
	swapUnderPress(t, tt, "Launch", func() { mails[0], mails[1] = mails[1], mails[0] })
	if selected == "b" {
		t.Error("release picked the mail that slid in")
	}
	// A view made with no mail shows the empty state; reordering the host slice
	// under a press leaves what is on screen alone, as it is not read again.
	tt = uitest.Open(t, padded(func() { Inbox(nil, &selected, InboxOptions{}) }), 500, 400)
	tt.Frame()
	if !exact(tt, "No mail here") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, `repeated "a"`, func() {
		Inbox([]Mail{twoMails()[0], twoMails()[0]}, &selected, InboxOptions{})
	})
}

func TestLabelsAndTemplatesKeepIdentity(t *testing.T) {
	labels := []MailLabel{{ID: "launch", Name: "Launch"}, {ID: "bugs", Name: "Bugs"}}
	on := map[string]bool{}
	tt := uitest.Open(t, padded(func() { MailLabels(labels, &on) }), 500, 200)
	settles(t, tt)
	swapUnderPress(t, tt, "Launch", func() { labels[0], labels[1] = labels[1], labels[0] })
	if on["bugs"] {
		t.Error("toggled the label that slid in")
	}
	replies := []SavedReply{{ID: "a", Title: "Thanks", Body: "x"}, {ID: "b", Title: "Later", Body: "y"}}
	selected := -1
	tt = uitest.Open(t, padded(func() { MessageTemplates(replies, &selected, MessageTemplatesOptions{}) }), 500, 400)
	settles(t, tt)
	swapUnderPress(t, tt, "Thanks", func() { replies[0], replies[1] = replies[1], replies[0] })
	if selected >= 0 && replies[selected].ID != "a" {
		t.Errorf("selected the reply that slid in: %d", selected)
	}
}

func TestAttachmentsSummary(t *testing.T) {
	files := []Attachment{{Name: "notes.pdf", Size: 2048}}
	tt := uitest.Open(t, padded(func() { MailAttachments(files, MailAttachmentsOptions{}) }), 500, 200)
	tt.Frame()
	if !exact(tt, "1 attachment · 2.0 KB") {
		t.Errorf("texts %q", tt.Texts())
	}
	// 巡检报告是自 tester 建立以来累计的，收尾这一断既盖住装配段也盖住后面的帧。
	quiet(t, tt)
	// A second view sums two files, as nothing is asked of the first again.
	two := []Attachment{{Name: "notes.pdf", Size: 2048}, {Name: "map.png", Size: 1024}}
	tt = uitest.Open(t, padded(func() { MailAttachments(two, MailAttachmentsOptions{}) }), 500, 200)
	tt.Frame()
	if !exact(tt, "2 attachments · 3.0 KB") {
		t.Errorf("texts %q", tt.Texts())
	}
	quiet(t, tt)
	panics(t, "invalid file", func() {
		MailAttachments([]Attachment{{Name: "a", Size: math.MaxInt64}, {Name: "b", Size: 1}}, MailAttachmentsOptions{})
	})
}

func TestLaterTodayHoldsWithinTheHour(t *testing.T) {
	zone := time.FixedZone("test", 0)
	a, okA := laterToday(time.Date(2026, 10, 23, 10, 5, 0, 0, zone))
	b, okB := laterToday(time.Date(2026, 10, 23, 10, 50, 0, 0, zone))
	if !okA || !okB || !a.Equal(b) || a.Hour() != 13 || a.Minute() != 0 {
		t.Errorf("later %v and %v differ within one hour", a, b)
	}
}

func TestSendLaterChoicesDiffer(t *testing.T) {
	var at, start time.Time
	tt := uitest.Open(t, padded(func() {
		c := ui.Current()
		if at.IsZero() {
			// The card is made once, so the time it was made at is kept for
			// what the choice should land on.
			start = c.Now()
			at = start
		}
		SendLater(&at, SendLaterOptions{})
	}), 500, 400)
	settles(t, tt)
	click(t, tt, "Monday morning")
	if !at.Equal(mondayAfter(start)) {
		t.Errorf("at %v", at)
	}
	sunday := time.Date(2026, 10, 25, 20, 0, 0, 0, time.UTC)
	for _, now := range []time.Time{sunday, sunday.AddDate(0, 0, 1), sunday.AddDate(0, 0, 6)} {
		m := mondayAfter(now)
		if m.Weekday() != time.Monday || m.Hour() != 9 || m.Sub(now) <= 24*time.Hour {
			t.Errorf("from %v, Monday choice %v is not past tomorrow", now.Weekday(), m)
		}
	}
}

func TestOutOfOfficeFoldsFields(t *testing.T) {
	var value AutoReply
	tt := uitest.Open(t, padded(func() {
		c := ui.Current()
		if value.Start.IsZero() {
			value = AutoReply{Start: c.Now(), End: c.Now().AddDate(0, 0, 1), Message: "Away until Monday"}
		}
		OutOfOffice(&value, OutOfOfficeOptions{})
	}), 500, 400)
	settles(t, tt)
	if exact(tt, "Start") || !exact(tt, "Automatic replies are off") {
		t.Errorf("texts %q", tt.Texts())
	}
	click(t, tt, "Out of office")
	settles(t, tt)
	if !exact(tt, "Start") || !tt.HasText("Replying") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestContactsLetters(t *testing.T) {
	people := []Contact{{ID: "s", Name: "Sofia Rossi", Email: "s@x.io"}, {ID: "d", Name: "Daniel Okafor", Email: "d@x.io"}}
	selected := ""
	tt := uitest.Open(t, padded(func() { Contacts(people, &selected, ContactsOptions{}) }), 500, 400)
	settles(t, tt)
	d, _ := tt.Find("D")
	s, _ := tt.Find("S")
	if d.W == 0 || s.Y <= d.Y {
		t.Errorf("letters not sorted: D %v S %v", d, s)
	}
	// No people at all is its own view, as the first one keeps its rows.
	tt = uitest.Open(t, padded(func() { Contacts(nil, &selected, ContactsOptions{}) }), 500, 400)
	tt.Frame()
	if !exact(tt, "No contacts") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestCallLoopsStop(t *testing.T) {
	sharing := true
	tt := uitest.Open(t, padded(func() { ScreenShare(&sharing, ScreenShareOptions{}) }), 500, 200)
	tt.Advance(time.Second)
	click(t, tt, "Stop")
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Error("stopped share still animates")
	}
	// 这两个 tester 只推进到「该停了」的那一眼，不等动画跑完，故不套 settles；
	// 巡检断言各自补在收尾。
	quiet(t, tt)
	playing := 0
	messages := []VoiceMessage{{ID: "v", Sender: "Daniel Okafor", Time: "10:24", Transcript: "Beta is up"}}
	tt = uitest.Open(t, padded(func() { Voicemail(messages, &playing, VoicemailOptions{}) }), 500, 400)
	tt.Advance(time.Second)
	click(t, tt, "Pause")
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() || tt.HasText("Beta is up") {
		t.Errorf("paused voicemail still plays: texts %q", tt.Texts())
	}
	quiet(t, tt)
}

func TestClockPastAnHour(t *testing.T) {
	if got := clock(time.Hour + 65*time.Second); got != "1:01:05" {
		t.Errorf("clock %q", got)
	}
	if got := clock(65 * time.Second); got != "01:05" {
		t.Errorf("clock %q", got)
	}
}

func TestUnsubscribeDoneNote(t *testing.T) {
	reason, confirmed := "", false
	tt := uitest.Open(t, padded(func() {
		Unsubscribe([]string{"Too many", "Never signed up"}, &reason, &confirmed, UnsubscribeOptions{})
	}), 500, 500)
	settles(t, tt)
	click(t, tt, "Never signed up")
	click(t, tt, "Unsubscribe")
	if !confirmed || !exact(tt, "You are unsubscribed") {
		t.Errorf("confirmed %v texts %q", confirmed, tt.Texts())
	}
	panics(t, `repeated "Other"`, func() {
		Unsubscribe([]string{"Other", "Other"}, &reason, &confirmed, UnsubscribeOptions{})
	})
}

func TestPriorityInboxEmptyAndRepeats(t *testing.T) {
	tt := uitest.Open(t, padded(func() { PriorityInbox(twoMails(), nil, PriorityInboxOptions{}) }), 500, 500)
	tt.Frame()
	if !exact(tt, "Nothing here") {
		t.Errorf("texts %q", tt.Texts())
	}
	// 只跑一帧就够看到空态，不等动画，巡检断言补在收尾。
	quiet(t, tt)
	panics(t, `repeated "a"`, func() {
		PriorityInbox(twoMails()[:1], twoMails()[:1], PriorityInboxOptions{})
	})
}

func TestReadingPaneKeepsIdentity(t *testing.T) {
	mails := append(twoMails(), Mail{ID: "c", Sender: "Priya Nair", Subject: "Copy pass", Time: "Mon"})
	mails[0].Body = "Three items left"
	selected := "a"
	tt := uitest.Open(t, padded(func() { ReadingPane(mails, &selected) }), 700, 400)
	settles(t, tt)
	swapUnderPress(t, tt, "Crash fix", func() { mails[1], mails[2] = mails[2], mails[1] })
	if selected == "c" {
		t.Error("release selected the mail that slid in")
	}
	panics(t, `selection "zz"`, func() {
		gone := "zz"
		ReadingPane(mails, &gone)
	})
}

func TestRecipientsLabelsAndRepeats(t *testing.T) {
	to, cc, bcc := []string{"maya@atlas.app"}, []string{}, []string{}
	tt := uitest.Open(t, padded(func() { Recipients(&to, &cc, &bcc, RecipientsOptions{}) }), 600, 300)
	settles(t, tt)
	click(t, tt, "Remove maya@atlas.app")
	if len(to) != 0 {
		t.Errorf("to %v", to)
	}
	panics(t, `Cc has an invalid address "nope"`, func() {
		bad := []string{"nope"}
		Recipients(&to, &bad, &bcc, RecipientsOptions{})
	})
}
