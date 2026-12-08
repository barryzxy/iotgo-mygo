package marketing

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// PricingCardOptions word the card; Current disables its button.
type PricingCardOptions struct {
	PlanWords
	Yearly, Current bool
}

// PricingCard is one plan with its features; cue Tap.
func PricingCard(p Plan, o PricingCardOptions) (root, choose ui.Element) {
	validPlan("PricingCard", p)
	o.fill()
	root, choose = planCard(p, o.Yearly, func() bool { return o.Current }, o.PlanWords)
	choose.OnClick(func() {
		if !o.Current {
			sound.Play(sound.Tap)
			kit.Log("PricingCard", "chosen", "yearly", o.Yearly)
		}
	})
	return root, choose
}
