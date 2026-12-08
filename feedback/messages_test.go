package feedback

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAlertAndFriends(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Gap(8)).Children(func() {
			Alert(ToneWarning, "Disk almost full", "Free some space.")
			InlineMessage(ToneSuccess, "Saved")
			Notice("inbox", "All caught up", "No new mail.")
			Callout(ToneInfo, "Tip", func() { ui.Text("Press K to search.") })
		})
	}, 500, 500)
	for _, s := range []string{"Disk almost full", "Free some space.", "Saved", "All caught up", "Tip", "Press K to search."} {
		find(t, tt, s)
	}
	settles(t, tt, "arrivals")
	panics(t, "unknown tone", func() { render(func() { Alert(Tone(9), "x", "") }) })
	panics(t, "empty alert", func() { render(func() { Alert(ToneInfo, "", "") }) })
	panics(t, "nil callout", func() { render(func() { Callout(ToneInfo, "x", nil) }) })
}

func TestDismissibleAlert(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		DismissibleAlert(ToneDanger, "Payment failed", "Card declined.", open, DismissibleAlertOptions{})
	}, 400, 200)
	tt.Advance(time.Second)
	before := baseline()
	click(t, tt, "Dismiss")
	if open.Get() {
		t.Fatalf("open %v", open.Get())
	}
	cues(t, before, sound.Close)
	settles(t, tt, "collapse")
	if tt.HasText("Payment failed") {
		t.Error("alert still shown")
	}
}

func TestBanner(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		Banner("A new version is out.", "Update", open, BannerOptions{Close: "Hide"})
	}, 500, 200)
	tt.Advance(time.Second)
	before := baseline()
	click(t, tt, "Update")
	click(t, tt, "Hide")
	if open.Get() {
		t.Fatalf("open %v", open.Get())
	}
	cues(t, before, sound.Tap, sound.Close)
	settles(t, tt, "banner collapse")
}

func TestToaster(t *testing.T) {
	acted := 0
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(style.Height(style.Fill), style.Justify(style.End)).Children(func() {
			ui.Button("Add").Style(style.AlignSelf(style.Start)).OnClick(func() {
				c.AddToast(ui.Toast{ID: "up", Title: "Uploaded", Description: "report.pdf", Type: "success", Timeout: -1,
					Action: "Open", OnAction: func() { acted++ }})
			})
		})
		Toaster(ToasterOptions{})
	}, 600, 400)
	before := baseline()
	click(t, tt, "Add")
	find(t, tt, "report.pdf")
	tt.Frame()
	cues(t, before, sound.Notify)
	settles(t, tt, "toast entry")
	click(t, tt, "Open")
	if acted != 1 {
		t.Fatalf("action ran %d times", acted)
	}
	click(t, tt, "Add")
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(2 * time.Second)
	if tt.HasText("report.pdf") {
		t.Error("toast not closed")
	}
	cues(t, before, sound.Notify, sound.Tap, sound.Notify, sound.Close)
	panics(t, "unknown type", func() {
		added := false
		ui.NewTester(func() {
			c := ui.Current()
			if !added {
				added = true
				c.AddToast(ui.Toast{Title: "x", Type: "odd"})
			}
			Toaster(ToasterOptions{})
		}, 200, 200).Frame()
	})
}

func TestToasterEscapeAndFirstBuild(t *testing.T) {
	added := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Watch(added.Get, func(bool, bool) {
			if added.Get() {
				c.AddToast(ui.Toast{ID: "a", Title: "Hello", Timeout: -1, Action: "Go"})
			}
		})
		Toaster(ToasterOptions{})
	}, 500, 300)
	added.Set(true)
	tt.Frame()
	if !tt.FrameRequested() && !tt.Animating() {
		t.Error("first toast did not slide in")
	}
	tt.Advance(time.Second)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if tt.HasText("Hello") {
		t.Fatal("Escape left the toast")
	}
	cues(t, before, sound.Close)
}

func TestToasterHiddenToasts(t *testing.T) {
	tick := ui.NewSignal(0)
	var batch []string
	var toClose string
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Watch(tick.Get, func(int, int) {
			for _, id := range batch {
				c.AddToast(ui.Toast{ID: id, Title: "Toast " + id, Timeout: -1})
			}
			batch = nil
			if toClose != "" {
				c.CloseToast(toClose)
				toClose = ""
			}
		})
		Toaster(ToasterOptions{})
	}, 600, 500)
	before := baseline()
	batch = []string{"A", "B", "C"}
	tick.Set(1)
	tt.Frame()
	batch = []string{"D"}
	tick.Set(2)
	tt.Frame()
	if tt.HasText("Toast A") {
		t.Fatal("oldest toast not hidden")
	}
	toClose = "D"
	tick.Set(3)
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("Toast A") {
		t.Fatal("hidden toast did not come back")
	}
	cues(t, before, sound.Notify, sound.Notify, sound.Notify, sound.Notify)
	toClose = "A"
	tick.Set(4)
	tt.Frame()
	batch = []string{"A"}
	tick.Set(5)
	tt.Frame()
	cues(t, before, sound.Notify, sound.Notify, sound.Notify, sound.Notify, sound.Notify)
}

func TestToastCard(t *testing.T) {
	tt := ui.NewTester(func() {
		ToastCard(ToneInfo, "Invite sent", "To ada@example.com", ToastCardOptions{Action: "Copy link"})
	}, 500, 200)
	before := baseline()
	click(t, tt, "Copy link")
	click(t, tt, "Close")
	cues(t, before, sound.Tap, sound.Close)
	settles(t, tt, "toast card")
}

func TestSnackbarInk(t *testing.T) {
	open := ui.NewSignal(true)
	var th ui.Theme
	tt := ui.NewTester(func() {
		c := ui.Current()
		th = *ui.Untrack(c.Theme)
		th.Inverse = th.Accent
		c.SetTheme(&th)
		Snackbar("MMMM", "", open)
	}, 400, 200)
	tt.Advance(time.Second)
	r := find(t, tt, "MMMM")
	img, inked := tt.Image(), false
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			inked = inked || p.R > 240 && p.G > 240 && p.B > 240
		}
	}
	if !inked {
		t.Error("message not drawn in Background over Inverse")
	}
}

func TestSnackbar(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() { Snackbar("Message archived", "Undo", open) }, 500, 200)
	before := baseline()
	open.Set(true)
	tt.Frame()
	tt.Frame()
	cues(t, before, sound.Notify)
	settles(t, tt, "snackbar rise")
	click(t, tt, "Undo")
	if open.Get() {
		t.Fatal("action did not close the bar")
	}
	cues(t, before, sound.Notify, sound.Tap)
}
