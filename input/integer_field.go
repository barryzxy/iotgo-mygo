package input

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// IntegerFieldOptions tune an IntegerField.
type IntegerFieldOptions struct {
	// Min and Max bound the value.
	Min, Max int
	// Step is what an arrow moves by; 1 when empty.
	Step int
	// Help and Error are caller copy.
	Help, Error string
}

// IntegerField types a whole number and nudges it by step.
func IntegerField(c *ui.Context, label string, value *int, o IntegerFieldOptions) ui.Element {
	if value == nil {
		panic("input: IntegerField needs a value")
	}
	if o.Step < 0 || o.Min > o.Max {
		panic("input: IntegerField needs a valid range and step")
	}
	if o.Step == 0 {
		o.Step = 1
	}
	t := c.Theme()
	root := ui.Column(c).FillWidth().Gap(t.Space(1))
	text := ui.Local(root, "text", func() string { return strconv.Itoa(*value) })
	return root.Children(func() {
		ui.Text(c, label).FontWeight(500)
		field, typed := numberBase(c), ui.Element{}
		stepped := false
		field.Children(func() {
			decrease := ui.ButtonBase(c).Label("Decrease " + label).Padding(t.Space(2)).TextColor(t.TextMuted)
			kit.Press(decrease).Children(func() { ui.Text(c, "−") })
			typed = ui.TextInputBase(c, text).Grow(1).Label(label)
			if changed(root, typed) {
				if n, err := strconv.Atoi(*text); err == nil && n >= o.Min && n <= o.Max {
					*value = n
				}
			}
			increase := ui.ButtonBase(c).Label("Increase " + label).Padding(t.Space(2)).TextColor(t.TextMuted)
			kit.Press(increase).Children(func() { ui.Text(c, "+") })
			step := 0
			if decrease.Clicked() {
				step = -o.Step
			} else if increase.Clicked() {
				step = o.Step
			}
			if step != 0 {
				next := min(o.Max, max(o.Min, *value+step))
				if next != *value {
					*value = next
					stepped = true
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("IntegerField", "changed", "value", *value)
				}
			}
		})
		hot := typed.Focused()
		if stepped || !hot {
			*text = strconv.Itoa(*value)
		}
		border := t.Border
		if o.Error != "" {
			border = t.Danger
		} else if hot {
			border = t.Accent
		}
		field.FillWidth().Border(1, border)
		if o.Error != "" {
			kit.Arrive(ui.Text(c, o.Error).TextColor(t.Danger).FontSize(t.Rem(0.85)), ui.Pose{Fade: 1}, 0)
		} else if o.Help != "" {
			kit.Muted(c, o.Help).FontSize(t.Rem(0.85))
		}
	})
}
