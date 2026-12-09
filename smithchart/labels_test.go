package smithchart

import (
	"testing"
)

// TestCrowdedFiguresGiveWayToThoseLaidFirst 密梯度的环数超过轴旁可写位数；
// 会与已写数字重叠的省略，读出带空隙的数列而非色块；
// 每条曲线仍绘制，环可读于两侧邻环之间。
func TestCrowdedFiguresGiveWayToThoseLaidFirst(t *testing.T) {
	crowded := disk{CX: 160, CY: 160, R: 160}
	for _, pal := range []Palette{DefaultPalette(nil), flatPalette()} {
		gap := figureGap(pal)
		want := netSlots(crowded, pal, FineResistance(), FineReactance(), true, true)
		if len(want) < 40 {
			t.Fatalf("the dense ladder lays out %d figures, want a printed chart's crowding", len(want))
		}
		var laid []slot
		for _, s := range want {
			if hasRoom(laid, s, gap) {
				laid = append(laid, s)
			}
		}
		if len(laid) == 0 || len(laid) >= len(want) {
			t.Errorf("a disk of 160 kept %d of the dense ladder's %d figures, want some room and some not",
				len(laid), len(want))
		}
		// 保留项不与邻居重叠；间距按预定排版索取，成可读数列。
		for j := range laid {
			if !hasRoom(laid[:j], laid[j], gap) {
				t.Errorf("the %dth figure kept is painted over one laid before it", j)
			}
		}
	}
}

// TestNamedGridKeepsEveryFigure 让位只针对密梯度，不能据此省略命名网格标数；
// 读数常用的少数环在应用尺寸下图上仍须每位可写。
func TestNamedGridKeepsEveryFigure(t *testing.T) {
	d := disk{CX: 160, CY: 160, R: 160}
	for _, pal := range []Palette{DefaultPalette(nil), flatPalette()} {
		gap := figureGap(pal)
		want := netSlots(d, pal, DefaultResistance(), DefaultReactance(), true, true)
		if len(want) != len(DefaultResistance())+len(DefaultReactance()) {
			t.Fatalf("the named grid lays out %d figures, want one for each of its rings and arcs", len(want))
		}
		var laid []slot
		for _, s := range want {
			if hasRoom(laid, s, gap) {
				laid = append(laid, s)
			}
		}
		if len(laid) != len(want) {
			t.Errorf("the named grid had to give up %d of its %d figures", len(want)-len(laid), len(want))
		}
	}
}

// TestTheReadingTakesTheRoomOnItsOwnAxis 读数携带的比值写在轴上，各阻环数字亦然；
// 同处叠合时环让位于读数；不相交则两者皆写。
func TestTheReadingTakesTheRoomOnItsOwnAxis(t *testing.T) {
	pal := flatPalette()
	d := disk{CX: 160, CY: 160, R: 160}
	// 负载 0.35+j0.9 距匹配中心 VSWR 5.33，r=5 环标在相近像素。
	ch := newChart(Props{Points: []Point{{Z: Z{R: 0.35, X: 0.9}, VSWR: true}}})
	laid := ch.bookReading(pal, d)
	if len(laid) != 1 {
		t.Fatalf("the reading booked %d figures, want its ratio's", len(laid))
	}
	if hasRoom(laid, netSlots(d, pal, []float64{5}, nil, true, false)[0], figureGap(pal)) {
		t.Error("the r = 5 figure was given room over the ratio written there")
	}
	// 两档外的环仍标数；无读数时不占位。
	if !hasRoom(laid, netSlots(d, pal, []float64{2}, nil, true, false)[0], figureGap(pal)) {
		t.Error("the r = 2 figure gave way to a ratio written nowhere near it")
	}
	plain := newChart(Props{}).bookReading(pal, d)
	if len(plain) != 0 {
		t.Errorf("a chart with nothing to read booked %d figures", len(plain))
	}
}
