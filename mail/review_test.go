package mail

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestContactCardLocalizedAction(t *testing.T) {
	action := ""
	person := Contact{ID: "ana", Name: "Ana", Email: "ana@example.com"}
	tt := uitest.Open(t, padded(func() {
		ContactCard(person, &action, ContactCardOptions{Call: "呼叫"})
	}), 500, 250)
	settles(t, tt)
	click(t, tt, "呼叫")
	if action != "call" {
		t.Errorf("action %q", action)
	}
}

func TestUnsubscribeRejectsUnknownReason(t *testing.T) {
	reason := "stale"
	confirmed, reported := false, false
	tt := uitest.Open(t, padded(func() {
		_, confirm := Unsubscribe([]string{"Too many"}, &reason, &confirmed, UnsubscribeOptions{})
		// The card is made once, so its own change event is what reports.
		confirm.OnChange(func() { reported = true })
	}), 500, 300)
	settles(t, tt)
	if err := tt.Click("Unsubscribe"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if confirmed || reported {
		t.Error("unknown reason confirmed")
	}
}

func TestEndedCallsStopUpdating(t *testing.T) {
	ended, accepted := true, true
	call := uitest.Open(t, padded(func() {
		c := ui.Current()
		CallScreen("Ana", c.Now().Add(-time.Minute), &ended, CallScreenOptions{})
	}), 500, 250)
	call.Advance(2 * time.Second)
	if call.FrameRequested() {
		t.Error("ended call timer still running")
	}
	// 两个画面各自只看「不再要帧」，下一个 tester 一建立就把报告水位抬高，
	// 所以巡检断言得紧跟在各自后面，不能只在末尾补一次。
	quiet(t, call)
	incoming := uitest.Open(t, padded(func() {
		declined := false
		IncomingCall("Ana", &accepted, &declined, IncomingCallOptions{})
	}), 500, 300)
	incoming.Advance(2 * time.Second)
	if incoming.FrameRequested() {
		t.Error("answered call ring still running")
	}
	quiet(t, incoming)
}

func TestSendLaterNextMonday(t *testing.T) {
	var at, start time.Time
	tt := uitest.Open(t, padded(func() {
		c := ui.Current()
		if at.IsZero() {
			// The card is made once, so the time it was made at decides
			// whether Monday is still ahead.
			start = c.Now()
			at = start
		}
		SendLater(&at, SendLaterOptions{})
	}), 500, 300)
	settles(t, tt)
	click(t, tt, "Monday morning")
	if at.Weekday() != time.Monday || !at.After(start) || at.Hour() != 9 {
		t.Errorf("at %v", at)
	}
}

func TestAttachmentSizeBoundaries(t *testing.T) {
	cases := map[int64]string{0: "0 B", 1023: "1023 B", 1024: "1.0 KB", 1048576: "1.0 MB"}
	for size, want := range cases {
		if got := bytes(size); got != want {
			t.Errorf("bytes(%d) = %q, want %q", size, got, want)
		}
	}
}
