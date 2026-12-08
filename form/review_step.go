package form

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReviewSection is a titled group of answers to review.
type ReviewSection struct {
	Title string
	Items []display.KeyValuePair
}

// ReviewStepOptions tune a ReviewStep.
type ReviewStepOptions struct {
	// Edit is the link text; EditFor formats its accessible name.
	Edit, EditFor string
}

// ReviewStep summarizes sections; Edit sets *edit to that section.
func ReviewStep(sections []ReviewSection, edit *int, o ReviewStepOptions) ui.Element {
	c := ui.Current()
	if len(sections) == 0 || edit == nil {
		panic("form: ReviewStep needs sections and an edit index")
	}
	def(&o.Edit, "Edit")
	def(&o.EditFor, "Edit %s")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(5)))
	return root.Children(func() {
		for i, s := range sections {
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
					ui.Text(s.Title).Style(style.FontWeight(600), style.Grow(1))
					kit.Click(button.Ghost(o.Edit).Label(fmt.Sprintf(o.EditFor, s.Title)), sound.Tap, func() {
						*edit = i
						root.SetChanged()
						kit.Log("ReviewStep", "edit", "section", i)
					})
				})
				display.DescriptionList(s.Items)
			})
		}
	})
}
