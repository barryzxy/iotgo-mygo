package mail

import (
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// narrow puts a view in a 320-DIP column.
func narrow(view func()) func() {
	return padded(func() { ui.Column().Style(style.Width(320)).Children(view) })
}

func inside(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok || r.W == 0 {
		t.Fatalf("%q missing: %q", name, tt.Texts())
	}
	if r.X+r.W > 330.5 {
		t.Errorf("%q ends at %.1f, past 330", name, r.X+r.W)
	}
}

func TestContactsDottedI(t *testing.T) {
	selected := ""
	people := []Contact{
		{ID: "irene", Name: "Irene Adler", Email: "irene@atlas.app"},
		{ID: "jules", Name: "Jules Martin", Email: "jules@atlas.app"},
		{ID: "irmak", Name: "ırmak Çelik", Email: "irmak@atlas.app"},
	}
	tt := uitest.Open(t, padded(func() { Contacts(people, &selected, ContactsOptions{}) }), 500, 400)
	settles(t, tt)
	n := 0
	for _, s := range tt.Texts() {
		if s == "I" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d I groups: %q", n, tt.Texts())
	}
}

func TestLaterTodayLocalHour(t *testing.T) {
	kathmandu := time.FixedZone("NPT", 5*3600+45*60)
	early, _ := laterToday(time.Date(2026, 10, 24, 10, 5, 0, 0, kathmandu))
	late, _ := laterToday(time.Date(2026, 10, 24, 10, 50, 0, 0, kathmandu))
	if !early.Equal(late) || early.Hour() != 13 || early.Minute() != 0 {
		t.Errorf("10:05 gives %v, 10:50 gives %v", early, late)
	}
	helsinki, err := time.LoadLocation("Europe/Helsinki")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2027, 10, 31, 0, 30, 0, 0, helsinki)
	if later, _ := laterToday(now); later.Sub(now) != 150*time.Minute {
		t.Errorf("repeated hour: %v is %v after %v", later, later.Sub(now), now)
	}
}

func TestRepeatChoiceReportsOnce(t *testing.T) {
	for _, tc := range []struct {
		name, choice string
		view         func(at *time.Time) ui.Element
	}{
		{"Snooze", "Tomorrow", func(at *time.Time) ui.Element { return Snooze(at, SnoozeOptions{}) }},
		{"SendLater", "Tomorrow morning", func(at *time.Time) ui.Element { return SendLater(at, SendLaterOptions{}) }},
	} {
		var at time.Time
		changes := 0
		// The card is made once, so the count comes from its own change event
		// rather than from asking it again on every frame.
		tt := uitest.Open(t, padded(func() {
			if at.IsZero() {
				at = ui.Current().Now()
			}
			tc.view(&at).OnChange(func() { changes++ })
		}), 500, 300)
		settles(t, tt)
		click(t, tt, tc.choice)
		tt.Advance(time.Second)
		click(t, tt, tc.choice)
		if changes != 1 {
			t.Errorf("%s: %d changes for one new value", tc.name, changes)
		}
	}
}

func TestChipsStayInside(t *testing.T) {
	long := "Customer support and escalation for Europe and Asia Pacific"
	selected := map[string]bool{}
	labels := []MailLabel{{ID: "work", Name: "Work", Color: style.Hex("#e5484d")}, {ID: "cs", Name: long, Color: style.Hex("#0090ff")}}
	tt := uitest.Open(t, narrow(func() { MailLabels(labels, &selected) }), 600, 300)
	settles(t, tt)
	inside(t, tt, long)

	to := []string{"customer.support.escalations.europe.asiapacific@atlas.app"}
	cc, bcc := []string{}, []string{}
	tt = uitest.Open(t, narrow(func() { Recipients(&to, &cc, &bcc, RecipientsOptions{}) }), 600, 300)
	settles(t, tt)
	inside(t, tt, "Remove "+to[0])
}

func TestVideoCaptionInsideTile(t *testing.T) {
	long := "Bartholomew Montgomery-Fitzwilliam"
	people := []Participant{
		{ID: "a", Name: "Maya Chen"}, {ID: "b", Name: "Daniel Okafor"}, {ID: "c", Name: "Priya Nair"},
		{ID: "d", Name: "Lucas Martin"}, {ID: "e", Name: "Sofia Rossi"}, {ID: "f", Name: long, Muted: true},
	}
	tt := uitest.Open(t, narrow(func() { VideoGrid(people) }), 600, 400)
	settles(t, tt)
	inside(t, tt, long)
}

func TestAttachmentNamesUnique(t *testing.T) {
	panics(t, "MailAttachments", func() {
		MailAttachments([]Attachment{{Name: "launch.pdf", Size: 10}, {Name: "launch.pdf", Size: 20}}, MailAttachmentsOptions{})
	})
}
