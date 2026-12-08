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
	t := ui.Untrack(c.Theme)
	w, h := t.Space(24), t.Space(8)
	root := ui.Column().Style(style.AlignSelf(style.Start), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Focusable().Role(ui.RoleGroup).Label(label)
	// The chosen cell and the editor are what the view reads as it paints: a
	// view is assembled once in 1.0, so the pick is a signal the host follows
	// both ways and the open editor a bound branch. sheet is the grid itself,
	// kept to take the focus back as the editor closes.
	where := host(at)
	editing := ui.NewSignal(false)
	draft := ui.NewSignal("")
	var sheet ui.Element
	root.Ref(&sheet)
	pick := func(r, col int) {
		if [2]int{r, col} == where.Peek() {
			return
		}
		where.Set([2]int{r, col})
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Spreadsheet", "chose", "row", r, "column", col)
	}
	edit := func() {
		r, col := where.Peek()[0], where.Peek()[1]
		draft.Set(cells[r][col])
		editing.Set(true)
		root.SetChanged()
		// One cue for the editor appearing, however it was opened.
		sound.Play(sound.Open)
		kit.Log("Spreadsheet", "editing")
	}
	// The arrows move the choice while the grid has the focus; the editor
	// takes them while it is open, so each stays out of the other's way.
	step := func(dr, dc int) {
		if editing.Peek() {
			return
		}
		r, col := where.Peek()[0]+dr, where.Peek()[1]+dc
		if valid(r, len(cells)) && valid(col, len(cells[0])) {
			pick(r, col)
		}
	}
	root.OnShortcut(0, ui.KeyUp, func() { step(-1, 0) })
	root.OnShortcut(0, ui.KeyDown, func() { step(1, 0) })
	root.OnShortcut(0, ui.KeyLeft, func() { step(0, -1) })
	root.OnShortcut(0, ui.KeyRight, func() { step(0, 1) })
	root.OnShortcut(0, ui.KeyEnter, func() {
		if !editing.Peek() {
			edit()
		}
	})
	gridLine := func(key any, content func()) {
		ui.Row().Key(key).Children(content)
	}
	headCell := func(s string, width float32) ui.Element {
		return ui.Row().Style(style.Width(width), style.Height(h)).Style(style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
			kit.Muted(s).Style(style.FontSize(t.Rem(0.75)))
		})
	}
	root.Children(func() {
		gridLine("head", func() {
			headCell("", t.Space(10))
			for col := range cells[0] {
				headCell(letters(col), w).Key(col)
			}
		})
		for r, row := range cells {
			r := r
			gridLine(r, func() {
				headCell(fmt.Sprint(r+1), t.Space(10))
				for col := range row {
					col := col
					on := func() bool { return where.Get() == [2]int{r, col} }
					box := ui.Row().Style(style.Width(w), style.Height(h)).Style(style.Align(style.Center), style.Padding(0, t.Space(2)), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Key(col)

					box.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.Accent, 0.14*unit(on())) }, ui.Snappy).Get))
					box.Children(func() {
						// The chosen cell shows its editor or its text as the
						// two say, rather than as they stood at build time.
						ui.Show(func() bool { return on() && editing.Get() }, func() {
							in := ui.TextInput(draft)
							in.Label(fmt.Sprintf("%s%d", letters(col), r+1))
							in.OnSubmit(func() {
								cells[r][col] = draft.Peek()
								editing.Set(false)
								sheet.Focus()
								root.SetChanged()
								sound.Play(sound.Tick)
								kit.Log("Spreadsheet", "saved", "row", r, "column", col)
							})
							in.OnShortcut(0, ui.KeyEscape, func() {
								editing.Set(false)
								sheet.Focus()
								root.SetChanged()
								// Leaving without a save is heard as leaving.
								sound.Play(sound.Close)
							})
							in.AutoFocus()
							in.Style(style.Width(style.Fill))
						}, func() {
							// The text reads the cell as it paints, so a saved
							// formula shows its new value.
							ui.Text(func() string { return displayText(cells, r, col) }).Style(style.SingleLine(true))
						})
					})
					box.OnClick(func() {
						sheet.Focus()
						if on() {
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
