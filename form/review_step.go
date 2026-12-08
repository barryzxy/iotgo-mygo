package form

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(5)))
	return root.Children(func() {
		for i, s := range sections {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
					ui.Text(s.Title).Style(style.FontWeight(600), style.Grow(1))
					button.Ghost(o.Edit).Label(fmt.Sprintf(o.EditFor, s.Title)).OnClick(func() {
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
