package notebook

import (
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/shell"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (nw *Window) quickNoteButton() {
	p := nw.ink()
	a := nw.a
	btn := iconBtn("sticky-note", a.tr("Quick Note"), iconPlain).Style(style.TextColor(p.faint))
	btn.Tooltip(a.tr("Jot something down and save it as a new note or append it here."))
	btn.OnClick(func() { a.ShowQuickNote() })
}

func (nw *Window) mindMapButton() {
	p := nw.ink()
	a := nw.a
	btn := iconBtn("git-fork", a.tr("Mind Map"), iconPlain).Style(style.TextColor(p.faint))
	btn.Tooltip(a.tr("Open a mind map of this note's headings and jump with one click."))
	btn.OnClick(func() {
		if _, ok := a.noteLib.NoteByID(nw.view.Selected); !ok {
			return
		}
		nw.mindMapOpen = true
		a.redraw()
	})
}

// ShowQuickNote opens the always-on-top quick-note panel (随手记).
// Hosts can call this from a menu; the notebook toolbar also has a button.
// Global OS hotkeys are not wired here — MyGo has no app-global shortcut API yet;
// window-level Ctrl+Alt+N is registered while the notebook is open.
func (b *Book) ShowQuickNote() {
	if b.noteWin == nil {
		b.openNoteWindow()
	}
	nw := b.noteWin
	if nw == nil {
		return
	}
	if nw.quickWin != nil {
		nw.quickWin.Show()
		nw.quickWin.Focus()
		return
	}
	sh := shell.NewWindow(shell.WindowOptions{
		Title:     b.tr("Quick Note"),
		Width:     420,
		Height:    280,
		MinWidth:  320,
		MinHeight: 200,
		StateKey:  "notebook-quick-note",
		Theme:     b.themeFn,
		Toasts:    feedback.ToasterOptions{Placement: func() feedback.ToastPlacement { return feedback.ToastBottom }},
		Content:   nw.quickNoteView,
	})
	nw.quickWin = sh.Window()
	nw.quickWin.SetAlwaysOnTop(true)
	if err := nw.quickWin.SetBackgroundColor(b.windowBG()); err != nil {
		b.log(LogWarn, "quick note window background", "error", err)
	}
	nw.quickWin.OnClosed(func() {
		nw.quickWin = nil
		nw.quickText = ""
		b.redraw()
	})
	b.placeOnMainDisplay(nw.quickWin)
	b.redraw()
}

func (nw *Window) quickNoteView() {
	a := nw.a
	ui.DynamicOn(kit.Hold(a.rev.Get), func(int) { nw.quickNoteOnce() })
}

func (nw *Window) quickNoteOnce() {
	a := nw.a
	c := ui.Current()
	if nw.quickToast != "" {
		c.Toast(nw.quickToast)
		nw.quickToast = ""
	}
	ui.Shortcut(ui.Ctrl|ui.Alt, ui.KeyN, func() {
		// already open
	})
	ui.Shortcut(ui.Cmd, ui.KeyEnter, func() {
		nw.quickSaveNew()
	})
	ui.Column().Style(style.Padding(12), style.Gap(8), style.Height(style.Fill), style.Width(style.Fill)).Children(func() {
		typography.Text(a.tr("Quick Note"), typography.TextOptions{}).Style(style.FontWeight(600), style.FontSize(16))
		typography.Text(a.tr("Write freely. Save as a new note, or append to the note open in the notebook."),
			typography.TextOptions{Color: style.Palette.TextMuted}).Style(style.Width(style.Fill))
		box := input.TextArea(&nw.quickText, input.TextAreaOptions{
			Placeholder: a.tr("Type a thought…"),
		})
		box.Style(style.Grow(1), style.MinHeight(100), style.Width(style.Fill))
		box.OnChange(func() { a.redraw() })
		ui.Row().Style(style.Gap(6), style.Justify(style.End), style.Width(style.Fill)).Children(func() {
			appendBtn := textBtn(a.tr("Append Here"), button.ButtonSoft)
			_, hasSel := a.noteLib.NoteByID(nw.view.Selected)
			appendBtn.Disabled(!hasSel || strings.TrimSpace(nw.quickText) == "")
			appendBtn.OnClick(func() { nw.quickAppend() })
			saveBtn := textBtn(a.tr("Save as New Note"), button.ButtonSolid)
			saveBtn.Disabled(strings.TrimSpace(nw.quickText) == "")
			saveBtn.OnClick(func() { nw.quickSaveNew() })
		})
	})
}

func (nw *Window) quickSay(msg string) {
	nw.quickToast = msg
	if nw.quickWin != nil {
		nw.quickWin.Invalidate()
	}
	nw.a.redraw()
}

func (nw *Window) quickSaveNew() {
	a := nw.a
	text := strings.TrimSpace(nw.quickText)
	if text == "" {
		return
	}
	title := firstLineTitle(text)
	body := text
	if got, ok := firstH1Body(text); ok {
		title, body = got, strings.TrimPrefix(strings.TrimSpace(text), "# "+got)
		body = strings.TrimSpace(body)
		body = strings.TrimPrefix(body, "\n")
	}
	now := time.Now()
	id := ""
	ok := a.notesWrite(func(l notes.Library) notes.Library {
		folder := a.chosenFolder(&nw.view)
		next, n := notes.NewNote(l, folder, now)
		id = n.ID
		next = notes.SetTitle(next, id, title, now)
		next = notes.SetBody(next, id, body, now)
		if a.o.App != "" {
			next = notes.SetAppSource(next, id, a.o.App, now)
		}
		return next
	})
	if !ok || id == "" {
		nw.quickSay(a.tr("Could not save the quick note."))
		return
	}
	a.notePoint(id, a.chosenFolder(&nw.view))
	nw.quickText = ""
	nw.quickSay(a.tr("Saved as a new note."))
	if nw.quickWin != nil {
		nw.quickWin.Close()
	}
}

func (nw *Window) quickAppend() {
	a := nw.a
	text := strings.TrimSpace(nw.quickText)
	id := nw.view.Selected
	if text == "" || id == "" {
		return
	}
	// 先把屏上那一篇 flush 下来，才能接在最新的正文后面。这一笔不能吞：noteFlush 返回
	// false 说明刚敲的字没落得下库，而下面读的是 a.noteLib 里那一份旧正文 —— 照样往下走
	// 会把末尾那句 Buffer.Set(body) 执行掉，用户看见的是自己刚写的半句被旧内容顶掉。
	// noteFlush 的注释里写的就是这条闸门，这里不能当它不存在。
	if !a.noteFlush(id) {
		// 不新开词条：用户要的是「没追加成功」这一句，而库里已经有现成的那一条。
		nw.quickSay(a.tr("Could not append the quick note."))
		return
	}
	n, ok := a.noteLib.NoteByID(id)
	if !ok {
		nw.quickSay(a.tr("No note is open to append to."))
		return
	}
	body := n.Body
	if strings.TrimSpace(body) != "" {
		body = strings.TrimRight(body, "\n") + "\n\n" + text
	} else {
		body = text
	}
	now := time.Now()
	if !a.notesWrite(func(l notes.Library) notes.Library {
		return notes.SetBody(l, id, body, now)
	}) {
		nw.quickSay(a.tr("Could not append the quick note."))
		return
	}
	if d := a.noteDrafts[id]; d != nil && d.state != nil && d.state.Buffer != nil {
		d.state.Buffer.Set(body)
		d.title = n.Title
	}
	nw.quickText = ""
	nw.quickSay(a.tr("Appended to the open note."))
	if nw.quickWin != nil {
		nw.quickWin.Close()
	}
}

func firstLineTitle(text string) string {
	for _, line := range strings.Split(text, "\n") {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		if strings.HasPrefix(s, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(s, "# "))
		}
		rs := []rune(s)
		if len(rs) > 40 {
			return string(rs[:40])
		}
		return s
	}
	return notes.UntitledLabel
}

func firstH1Body(text string) (title string, ok bool) {
	for _, line := range strings.Split(text, "\n") {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		if strings.HasPrefix(s, "# ") && !strings.HasPrefix(s, "## ") {
			return strings.TrimSpace(s[2:]), true
		}
		return "", false
	}
	return "", false
}

// registerNotebookShortcuts wires in-window shortcuts while the notebook is focused.
func (nw *Window) registerNotebookShortcuts() {
	a := nw.a
	ui.Shortcut(ui.Ctrl|ui.Alt, ui.KeyN, func() {
		a.ShowQuickNote()
	})
	ui.Shortcut(ui.Ctrl|ui.Cmd, ui.KeyM, func() {
		if _, ok := a.noteLib.NoteByID(nw.view.Selected); ok {
			nw.mindMapOpen = true
			a.redraw()
		}
	})
}
