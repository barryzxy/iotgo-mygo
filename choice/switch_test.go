package choice

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
)

// OnChange 叠在 kit.Change 后面时必须已经能读到宿主 *bool：ptrBool 的写回排在
// Flush 里，Change 若不先刷，宿主武装计时器 / keep 设置会漏掉这一击。
func TestSwitchOnlyOnChangeSeesHostPointer(t *testing.T) {
	on, saw := false, false
	tt := uitest.Open(t, func() {
		SwitchOnly("Hotplug", &on).OnChange(func() { saw = on })
	}, 200, 80)
	before := baseline()
	click(t, tt, "Hotplug")
	if !on || !saw {
		t.Fatalf("on %v saw %v in OnChange", on, saw)
	}
	cues(t, before, sound.Toggle)
	quiet(t, tt)
}

func TestSwitchOnChangeSeesHostPointer(t *testing.T) {
	on, saw := false, false
	tt := uitest.Open(t, func() {
		Switch("Auto Reconnect", &on).OnChange(func() { saw = on })
	}, 280, 80)
	click(t, tt, "Auto Reconnect")
	if !on || !saw {
		t.Fatalf("on %v saw %v in OnChange", on, saw)
	}
	// The app may flip its own field later; the pill has to follow.
	on = false
	tt.Advance(2 * time.Second)
	if tt.Checked("Auto Reconnect") {
		t.Errorf("the switch kept the state the host dropped: %v", on)
	}
	quiet(t, tt)
}
