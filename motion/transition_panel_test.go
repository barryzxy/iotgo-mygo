package motion

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTransitionPanel(t *testing.T) {
	active := 0
	tt := ui.NewTester(func(c *ui.Context) {
		TransitionPanel(c, active, []func(){
			func() { ui.Text(c, "one").Label("one") },
			func() { ui.Text(c, "two").Label("two") },
		}, TransitionPanelOptions{})
	}, 200, 100)
	if _, ok := tt.Find("one"); !ok {
		t.Error("active panel missing")
	}
	if _, ok := tt.Find("two"); ok {
		t.Error("inactive panel mounted")
	}
	active = 1
	tt.Frame()
	settles(t, tt, "panel swap")
	if _, ok := tt.Find("two"); !ok {
		t.Error("new panel missing")
	}
	if _, ok := tt.Find("one"); ok {
		t.Error("old panel still mounted")
	}
	panics(t, "no panels", func() { render(func(c *ui.Context) { TransitionPanel(c, 0, nil, TransitionPanelOptions{}) }) })
	panics(t, "nil panel", func() { render(func(c *ui.Context) { TransitionPanel(c, 0, []func(){nil}, TransitionPanelOptions{}) }) })
}
