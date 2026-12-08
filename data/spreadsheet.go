package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Spreadsheet is a grid of cells; Enter edits.
func Spreadsheet(label string, cells [][]string, at *[2]int) ui.Element {
	c := ui.Current()
	if label == "" || len(cells) == 0 || len(cells[0]) == 0 || at == nil || !valid(at[0], len(cells)) || !valid(at[1], len(cells[0])) {
		panic(fmt.Sprintf("data: Spreadsheet %q needs cells and a chosen cell in them", label))
	}
	for _, r := range cells {
		if len(r) != len(cells[0]) {
			panic(fmt.Sprintf("data: Spreadsheet %q rows need the same length", label))
		}
	}
	t := c.Theme()
	w, h := t.Space(24), t.Space(8)
	root := ui.Column().Style(style.AlignSelf(style.Start), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Focusable().Role(ui.RoleGroup).Label(label)
	sheet := ui.NewSignal(ui.Handle{})
	field := ui.NewSignal(ui.Handle{})
	editing := ui.NewSignal(false)
	draft := ui.NewSignal("")
	root.Bind(sheet)
	pick := func(r, col int) {
		if [2]int{r, col} == *at {
			return
		}
		*at, *editing = [2]int{r, col}, false
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Spreadsheet", "chose", "row", r, "column", col)
	}
	edit := func() {
		*editing, *draft = true, cells[at[0]][at[1]]
		field.Focus()
		root.SetChanged()
		// One cue for the editor appearing, however it was opened.
		sound.Play(sound.Open)
		kit.Log("Spreadsheet", "editing")
	}
	if !*editing {
		r, col := at[0], at[1]
		switch {
		case root.Shortcut(0, ui.KeyUp) && r > 0:
			pick(r-1, col)
		case root.Shortcut(0, ui.KeyDown) && r < len(cells)-1:
			pick(r+1, col)
		case root.Shortcut(0, ui.KeyLeft) && col > 0:
			pick(r, col-1)
		case root.Shortcut(0, ui.KeyRight) && col < len(cells[0])-1:
			pick(r, col+1)
		case root.Shortcut(0, ui.KeyEnter):
			edit()
		}
	}
	gridLine := func(content func()) { ui.Row().Children(content) }
	headCell := func(s string, width float32) {
		ui.Row().Style(style.Width(width), style.Height(h)).Style(style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
			kit.Muted(s).Style(style.FontSize(t.Rem(0.75)))
		})
	}
	root.Children(func() {
		gridLine(func() {
			headCell("", t.Space(10))
			for col := range cells[0] {
				c.Key(col)
				headCell(letters(col), w)
			}
		})
		for r, row := range cells {
			c.Key(r)
			gridLine(func() {
				headCell(fmt.Sprint(r+1), t.Space(10))
				for col := range row {

					on := *at == [2]int{r, col}
					box := ui.Row().Style(style.Width(w), style.Height(h)).Style(style.Align(style.Center), style.Padding(0, t.Space(2)), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Key(col)

					box.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.Accent, 0.14*unit(on)) }, ui.Snappy).Get))
					box.Children(func() {
						if on && *editing {
							in := ui.TextInputBase(draft).Label(fmt.Sprintf("%s%d", letters(col), r+1)).Style(style.Width(style.Fill)).Bind(field)
							switch {
							case in.Submitted():
								cells[r][col], *editing = *draft, false
								sheet.Focus()
								root.SetChanged()
								sound.Play(sound.Tick)
								kit.Log("Spreadsheet", "saved", "row", r, "column", col)
							case in.Shortcut(0, ui.KeyEscape):
								*editing = false
								sheet.Focus()
								root.SetChanged()
								// Leaving without a save is heard as leaving.
								sound.Play(sound.Close)
							}
							return
						}
						ui.Text(displayText(cells, r, col)).Style(style.SingleLine(true))
					})
					box.OnClick(func() {
						sheet.Focus()
						if on {
							edit()
						} else {
							pick(r, col)
						}
					})
				}
			})
		}
	})
	return root
}
