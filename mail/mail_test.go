package mail

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInbox(t *testing.T) {
	selected := ""
	tt := uitest.Open(t, padded(func() { Inbox([]Mail{testMail()}, &selected, InboxOptions{}) }), 500, 220)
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
	tt := uitest.Open(t, padded(func() { MailRow(testMail(), &archived) }), 500, 220)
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
	tt := uitest.Open(t, padded(func() { MailRow(testMail(), &archived) }), 900, 700)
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
	tt := uitest.Open(t, padded(func() {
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
	tt := uitest.Open(t, padded(func() {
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

// 宿主在外面把草稿填齐，Send 就该点得动：valid() 读的是三根镜像，不是一次快照。
func TestComposeWindowFollowsHost(t *testing.T) {
	var value Compose
	sent := false
	tt := uitest.Open(t, padded(func() {
		_, send := ComposeWindow(&value, ComposeWindowOptions{})
		send.OnChange(func() { sent = true })
	}), 500, 400)
	settles(t, tt)
	click(t, tt, "Send")
	if sent {
		t.Fatal("空草稿居然发得出去")
	}
	value = Compose{To: "ana@example.com", Subject: "Release", Body: "Ready"}
	tt.Advance(time.Second)
	click(t, tt, "Send")
	if !sent {
		t.Errorf("宿主填齐草稿后 Send 仍点不动（sent=%v）", sent)
	}
	quiet(t, tt)
}

func TestRecipients(t *testing.T) {
	to := []string{"ana@example.com", "ben@example.com"}
	cc, bcc := []string{}, []string{}
	tt := uitest.Open(t, padded(func() { Recipients(&to, &cc, &bcc, RecipientsOptions{}) }), 600, 250)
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
	tt := uitest.Open(t, padded(func() { Folders(folders, &selected) }), 500, 220)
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
	tt := uitest.Open(t, padded(func() { MailLabels(labels, &selected) }), 500, 180)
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
	tt := uitest.Open(t, padded(func() { MailThread(messages, &open) }), 500, 300)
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

// 宿主整张换掉展开表，正文的显隐得跟着调：桥原先只赶得上装配那一帧。
func TestMailThreadFollowsHost(t *testing.T) {
	open := map[string]bool{"m2": true}
	messages := []ThreadMessage{{ID: "m1", Sender: "Ana", Body: "First", Time: "09:00"}, {ID: "m2", Sender: "Ben", Body: "Last", Time: "10:00"}}
	tt := uitest.Open(t, padded(func() { MailThread(messages, &open) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("Last") || tt.HasText("First") {
		t.Fatalf("起手展开 %v texts %q", open, tt.Texts())
	}
	open = map[string]bool{"m1": true, "m2": false}
	tt.Advance(time.Second)
	if !tt.HasText("First") || tt.HasText("Last") {
		t.Errorf("宿主换掉 *open 后 texts %q", tt.Texts())
	}
	quiet(t, tt)
}

func TestMailAttachments(t *testing.T) {
	tt := uitest.Open(t, padded(func() {
		MailAttachments([]Attachment{{Name: "notes.pdf", Size: 2048}}, MailAttachmentsOptions{})
	}), 500, 180)
	settles(t, tt)
	if !tt.HasText("notes.pdf") || !tt.HasText("2.0 KB") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSnooze(t *testing.T) {
	var at, start time.Time
	tt := uitest.Open(t, padded(func() {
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
	tt := uitest.Open(t, padded(func() {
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
	tt := uitest.Open(t, padded(func() { Notification(notice, &opened) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "New reply")
	if !opened {
		t.Error("notification not opened")
	}
	cues(t, before, sound.Tap)
}

// 读过一遍，右上角那颗点得灭。*opened 原先没镜像，小红点、背景与字重读的都是
// 装配那一眼的值——点了像没点，宿主在外面标未读也不会亮回来。
func TestNotificationDotFollowsHost(t *testing.T) {
	th := ui.LightTheme()
	opened := false
	notice := Notice{ID: "n1", Text: "New reply", Time: "now"}
	tt := uitest.Open(t, padded(func() { Notification(notice, &opened) }), 500, 180)
	settles(t, tt)
	r, ok := tt.Find("New reply")
	if !ok {
		t.Fatal("找不到通知那一行")
	}
	// 只数行首右侧那一段：左上角的 icon 块也抹着强调色，整张图比会被它干扰。
	lit := func() int {
		n := 0
		for x := int(r.X+r.W) - 28; x < int(r.X+r.W)-4; x++ {
			for y := int(r.Y) + 4; y < int(r.Y+r.H)-4; y++ {
				if p := tt.Image().RGBAAt(x, y); p.R == th.Accent.R && p.G == th.Accent.G && p.B == th.Accent.B {
					n++
				}
			}
		}
		return n
	}
	if lit() == 0 {
		t.Fatal("未读时就没画上小红点，这一发测不出东西")
	}
	click(t, tt, "New reply")
	tt.Advance(time.Second)
	if lit() != 0 {
		t.Errorf("点开之后小红点还亮着（%d 像素）", lit())
	}
	opened = false
	tt.Advance(time.Second)
	if lit() == 0 {
		t.Errorf("宿主把 *opened 改回未读，小红点没亮回来")
	}
	quiet(t, tt)
}

func TestNotificationSettings(t *testing.T) {
	settings := []NotificationSetting{{Event: "Replies", Email: true}}
	tt := uitest.Open(t, padded(func() { NotificationSettings(&settings, NotificationSettingsOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Replies Push")
	if !settings[0].Push || !settings[0].Email {
		t.Errorf("settings %+v", settings[0])
	}
	cues(t, before, sound.Toggle)
}

// 宿主换掉整片设置表、或就地改一格，那颗开关得亮回来：行只装配一次，靠的是镜像。
func TestNotificationSettingsFollowsHost(t *testing.T) {
	settings := []NotificationSetting{{Event: "Replies", Email: true}}
	tt := uitest.Open(t, padded(func() { NotificationSettings(&settings, NotificationSettingsOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.Checked("Replies Email") || tt.Checked("Replies Push") {
		t.Fatalf("起手勾选 %+v checked=%v/%v", settings[0], tt.Checked("Replies Email"), tt.Checked("Replies Push"))
	}
	settings = []NotificationSetting{{Event: "Replies", Email: true, Push: true}}
	tt.Advance(time.Second)
	if !tt.Checked("Replies Push") {
		t.Errorf("宿主换整片 settings 后 Push=%v", tt.Checked("Replies Push"))
	}
	settings[0].Email = false
	tt.Advance(time.Second)
	if tt.Checked("Replies Email") {
		t.Errorf("宿主就地写 settings[0].Email=false 后 Email=%v", tt.Checked("Replies Email"))
	}
	quiet(t, tt)
}

func TestSignature(t *testing.T) {
	text := "Ana"
	tt := uitest.Open(t, padded(func() { Signature(&text, SignatureOptions{}) }), 500, 300)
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
	tt := uitest.Open(t, padded(func() {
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

// 宿主在外面改自动回复的开关与日期，视图得跟着换：桥原先只赶得上装配那一帧。
func TestOutOfOfficeFollowsHost(t *testing.T) {
	var value AutoReply
	tt := uitest.Open(t, padded(func() {
		c := ui.Current()
		if value.Start.IsZero() {
			value = AutoReply{Enabled: true, Start: c.Now(), End: c.Now().AddDate(0, 0, 1), Message: "Away"}
		}
		OutOfOffice(&value, OutOfOfficeOptions{})
	}), 500, 350)
	settles(t, tt)
	if !tt.HasText("Replying") {
		t.Fatalf("起手没画上日期行 texts %q", tt.Texts())
	}
	first := fmt.Sprintf("Replying %s – %s", value.Start.Format("Jan 2"), value.End.Format("Jan 2"))
	value.End = value.Start.AddDate(0, 0, 9)
	tt.Advance(time.Second)
	want := fmt.Sprintf("Replying %s – %s", value.Start.Format("Jan 2"), value.End.Format("Jan 2"))
	if want == first || !tt.HasText(want) || tt.HasText(first) {
		t.Errorf("宿主写 End 后 texts %q want %q（不再 %q）", tt.Texts(), want, first)
	}
	value.Enabled = false
	tt.Advance(time.Second)
	if !tt.HasText("Automatic replies are off") {
		t.Errorf("宿主写 Enabled=false 后 texts %q", tt.Texts())
	}
	quiet(t, tt)
}
