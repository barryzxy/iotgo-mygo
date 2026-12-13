package notebook

import (
	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mindMapDialog is a read-only heading map: click a node to jump in the note.
func (nw *Window) mindMapDialog() {
	if !nw.mindMapOpen {
		return
	}
	a := nw.a
	d := a.noteDraftOf(nw.view.Selected)
	body := ""
	title := a.tr("Untitled")
	if d != nil {
		title = d.title
		if d.state != nil && d.state.Buffer != nil {
			body = d.state.Buffer.String()
		}
	} else if n, ok := a.noteLib.NoteByID(nw.view.Selected); ok {
		title = n.Title
		body = n.Body
	}
	items := notes.Outline(body)
	tree := notes.OutlineTree(items)

	overlay.Modal(a.tr("Mind Map"), &nw.mindMapOpen,
		overlay.ModalOptions{
			Close:  a.tr("Close"),
			Closed: a.bumpLater,
			Width:  560,
			Footer: func() {
				ui.Row().Style(style.Justify(style.End), style.Width(style.Fill)).Children(func() {
					textBtn(a.tr("Close"), button.ButtonSoft).OnClick(func() {
						nw.mindMapOpen = false
						a.redraw()
					})
				})
			},
		}, func() {
			typography.Text(title, typography.TextOptions{}).Style(
				style.FontSize(18), style.FontWeight(600), style.Width(style.Fill), style.Margin(0, 0, 10, 0))
			if len(tree) == 0 {
				typography.Text(a.tr("No headings in this note yet. Add # headings to build a mind map."),
					typography.TextOptions{Color: style.Palette.TextMuted}).Style(style.Width(style.Fill))
				return
			}
			ui.Column().Style(style.Gap(4), style.Width(style.Fill), style.MaxHeight(420)).Children(func() {
				// Root chip
				root := textBtn("◎ "+title, button.ButtonSoft)
				root.Style(style.AlignSelf(style.Start))
				root.OnClick(func() {
					nw.jumpMindMap(0)
				})
				for _, br := range tree {
					br := br
					pad := float32(br.Depth+1) * 18
					label := br.Item.Text
					if label == "" {
						label = a.tr("Untitled")
					}
					prefix := "├ "
					if !br.Branch && br.Depth > 0 {
						prefix = "└ "
					}
					row := ui.Row().Style(style.Gap(4), style.Align(style.Center), style.Padding(0, 0, 0, pad), style.Width(style.Fill))
					row.Children(func() {
						btn := textBtn(prefix+label, button.ButtonGhost)
						btn.Style(style.AlignSelf(style.Start))
						btn.OnClick(func() {
							nw.jumpMindMap(br.Item.Line)
						})
					})
				}
			})
		})
}

func (nw *Window) jumpMindMap(line int) {
	a := nw.a
	nw.mindMapOpen = false
	body := ""
	if d := a.noteDraftOf(nw.view.Selected); d != nil && d.state != nil && d.state.Buffer != nil {
		body = d.state.Buffer.String()
	} else if n, ok := a.noteLib.NoteByID(nw.view.Selected); ok {
		body = n.Body
	}
	for _, item := range notes.Outline(body) {
		if item.Line == line {
			nw.noteJumpTo(item)
			break
		}
	}
	a.redraw()
}
