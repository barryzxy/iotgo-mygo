package display

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBadgeIcon(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) { Badge(c, "Live", BadgeOptions{Icon: "wifi"}) }, 300, 200)
	settles(t, tt, "Badge icon")
	find(t, tt, "Live")
	panics(t, "Badge icon name", func() {
		ui.Render(func(c *ui.Context) { Badge(c, "Live", BadgeOptions{Icon: "no-such-icon"}) }, 10, 10, 1)
	})
}
