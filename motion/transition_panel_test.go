package motion

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestTransitionPanel(t *testing.T) {
	active := ui.NewSignal(0)
	tt := uitest.Open(t, func() {
		TransitionPanel(active, []func(){
			func() { ui.Text("one").Label("one") },
			func() { ui.Text("two").Label("two") },
		}, TransitionPanelOptions{})
	}, 200, 100)
	if _, ok := tt.Find("one"); !ok {
		t.Error("active panel missing")
	}
	if _, ok := tt.Find("two"); ok {
		t.Error("inactive panel mounted")
	}
	active.Set(1)
	tt.Frame()
	settles(t, tt, "panel swap")
	if _, ok := tt.Find("two"); !ok {
		t.Error("new panel missing")
	}
	if _, ok := tt.Find("one"); ok {
		t.Error("old panel still mounted")
	}
	panics(t, "no panels", func() {
		a := ui.NewSignal(0)
		render(func() { TransitionPanel(a, nil, TransitionPanelOptions{}) })
	})
	panics(t, "nil panel", func() {
		a := ui.NewSignal(0)
		render(func() { TransitionPanel(a, []func(){nil}, TransitionPanelOptions{}) })
	})
	quiet(t, tt)

}
