package typography

import (
	"math"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// 五件数值文案都改成收 ui.FloatValue/kit.CountValue/kit.SpanValue 了，测试就把值挂在
// 信号上：1.0 的视图只装配一轮，改普通变量到不了元素，滚动的数位也就没东西可滚。

func TestNumber(t *testing.T) {
	value := ui.NewSignal(1234.5)
	tt := uitest.Open(t, func() { Number(value) }, 300, 200)
	find(t, tt, "1,234.5")
	value.Set(12345.5)
	tt.Frame()
	settles(t, tt, "Number")
	find(t, tt, "12,345.5")
	for _, bad := range []float64{math.NaN(), math.Inf(1)} {
		panics(t, "Number", func() { ui.Render(func() { Number(bad) }, 10, 10, 1) })
	}
	quiet(t, tt)
}

func TestMoney(t *testing.T) {
	amount := ui.NewSignal(1234.5)
	tt := uitest.Open(t, func() { Money(amount, "USD") }, 300, 200)
	find(t, tt, "USD 1,234.50")
	amount.Set(5)
	tt.Frame()
	settles(t, tt, "Money")
	find(t, tt, "USD 5.00")
	panics(t, "Money currency", func() { ui.Render(func() { Money(1, "") }, 10, 10, 1) })
	panics(t, "Money NaN", func() { ui.Render(func() { Money(math.NaN(), "USD") }, 10, 10, 1) })
	quiet(t, tt)
}

func TestPercent(t *testing.T) {
	value := ui.NewSignal(0.25)
	tt := uitest.Open(t, func() { Percent(value) }, 300, 200)
	find(t, tt, "25%")
	value.Set(-0.5)
	tt.Frame()
	settles(t, tt, "Percent")
	find(t, tt, "-50%")
	panics(t, "Percent NaN", func() { ui.Render(func() { Percent(math.NaN()) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestBytes(t *testing.T) {
	n := ui.NewSignal[int64](1500)
	tt := uitest.Open(t, func() { Bytes(n) }, 300, 200)
	find(t, tt, "1.5 KB")
	n.Set(2000000)
	tt.Frame()
	settles(t, tt, "Bytes")
	find(t, tt, "2 MB")
	panics(t, "Bytes negative", func() { ui.Render(func() { Bytes(int64(-1)) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestDuration(t *testing.T) {
	d := ui.NewSignal(time.Hour + 4*time.Minute)
	tt := uitest.Open(t, func() { Duration(d) }, 300, 200)
	find(t, tt, "1h 4m")
	d.Set(90 * time.Second)
	tt.Frame()
	settles(t, tt, "Duration")
	find(t, tt, "1m 30s")
	panics(t, "Duration negative", func() { ui.Render(func() { Duration(-time.Second) }, 10, 10, 1) })
	quiet(t, tt)
}
