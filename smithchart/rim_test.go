package smithchart

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestRimDegreesAreTheAngleRoundTheEdge 缘上角度为 Γ 相角；2° 一步共 180 刻度，每 10° 标数。
func TestRimDegreesAreTheAngleRoundTheEdge(t *testing.T) {
	marks := RimDegrees(rimDegreesStep, rimDegreesLabel)
	if len(marks) != 180 {
		t.Fatalf("the angle scale carries %d marks, want one every 2 degrees", len(marks))
	}
	// 左缘短路处起标 180°。
	if marks[0].Label != "180" {
		t.Errorf("the angle scale begins %q", marks[0].Label)
	}
	if !nearly(marks[0].Angle, math.Pi) {
		t.Errorf("180 degrees stands at %v, not the short circuit", marks[0].Angle)
	}
	numbered, last := 0, ""
	for _, m := range marks {
		if m.Label == "" {
			continue
		}
		numbered++
		last = m.Label
		// 数字与 RimMark.Angle 一致。
		a, err := strconv.ParseFloat(strings.Replace(m.Label, minus, "-", 1), 64)
		if err != nil {
			t.Fatalf("the angle scale is numbered %q", m.Label)
		}
		if got := At(m.Angle, 1).Angle() * 180 / math.Pi; math.Abs(got-a) > 1e-9 {
			t.Errorf("the mark numbered %s stands at %v degrees", m.Label, got)
		}
	}
	if numbered != 36 {
		t.Errorf("the angle scale numbers %d of its marks, want every tenth degree", numbered)
	}
	// 末标 −170°，不回绕第二次 180°。
	if last != minus+"170" {
		t.Errorf("the angle scale's last figure is %q, want −170", last)
	}
	// 主点：上 90°、右 0°、下 −90°。
	for _, want := range []struct {
		label string
		angle float64
	}{{"90", math.Pi / 2}, {"0", 0}, {minus + "90", -math.Pi / 2}} {
		var found *RimMark
		for i := range marks {
			if marks[i].Label == want.label {
				found = &marks[i]
			}
		}
		if found == nil {
			t.Fatalf("the angle scale never writes %q", want.label)
		}
		if !nearly(found.Angle, want.angle) {
			t.Errorf("%q is written at %v, not %v", want.label, found.Angle, want.angle)
		}
	}
	// 非法步长/标数参数应得空角度刻度。
	if len(RimDegrees(0, 10)) != 0 || len(RimDegrees(5, 2)) != 0 {
		t.Error("an impossible graduation of the degrees was taken for a scale")
	}
}

// TestRimLoadColumnNumbersTheSamePlacesTheOtherWay 两列波长互为半波长，短路与开路同点。
func TestRimLoadColumnNumbersTheSamePlacesTheOtherWay(t *testing.T) {
	gen, load := RimTicks(rimStep, rimLabel), RimTicksLoad(rimStep, rimLabel)
	if len(gen) != 250 || len(load) != 250 {
		t.Fatalf("the wavelength columns carry %d and %d marks, want 250 apiece", len(gen), len(load))
	}
	numbered, last := 0, ""
	for i := range gen {
		if gen[i].Angle != load[i].Angle {
			t.Fatalf("the two columns disagree about where mark %d stands", i)
		}
		if (gen[i].Label == "") != (load[i].Label == "") {
			t.Fatalf("mark %d is numbered in one column and not the other", i)
		}
		if gen[i].Label == "" {
			continue
		}
		numbered++
		last = load[i].Label
		// 两列数字之和为 0.5（半波长）。
		g, err := strconv.ParseFloat(gen[i].Label, 64)
		if err != nil {
			t.Fatalf("the generator column is numbered %q", gen[i].Label)
		}
		l, err := strconv.ParseFloat(strings.Replace(load[i].Label, minus, "-", 1), 64)
		if err != nil {
			t.Fatalf("the load column is numbered %q", load[i].Label)
		}
		if math.Abs(g+l-0.5) > 1e-12 {
			t.Errorf("%s toward the generator is %s toward the load", gen[i].Label, load[i].Label)
		}
	}
	if numbered != 50 {
		t.Errorf("the load column numbers %d of its marks, want fifty", numbered)
	}
	// 负载列自短路 0.50 起，末标 0.01；刻密于标。
	if load[0].Label != "0.50" {
		t.Errorf("the load column begins %q, want 0.50", load[0].Label)
	}
	if last != "0.01" {
		t.Errorf("the load column ends %q, want 0.01", last)
	}
	if len(RimTicksLoad(0, 0.01)) != 0 {
		t.Error("a load scale of no step marks the rim")
	}
}

// TestTheRimAsksRoomForItsOwnFurthestColumn rimRoom 按最外列与最宽字计算边距。
func TestTheRimAsksRoomForItsOwnFurthestColumn(t *testing.T) {
	pal := DefaultPalette(nil)
	if got := rimRoom(pal, Labels{}); got != 0 {
		t.Errorf("a chart that writes no column of the rim asks for %v of room", got)
	}
	// 多列只增 rimRoom，外列不可被盒边裁切。
	for _, less := range []Labels{{Rings: true}, {RimLoad: true}, {RimDegrees: true}, {Rings: true, RimLoad: true}} {
		for _, more := range []Labels{{Rings: true, RimLoad: true}, AllLabels(), {RimLoad: true, RimDegrees: true}, AllLabels()} {
			if !hasColumn(less, more) {
				continue
			}
			if a, b := rimRoom(pal, less), rimRoom(pal, more); a > b {
				t.Errorf("%+v asks %v of room while the columns added to it ask %v", less, a, b)
			}
		}
	}
}

// TestRimColumnsAreSpacedByTheFiguresTheyWrite 三列外叠，沿 rim 旋转数字，径向间距约半字高。
func TestRimColumnsAreSpacedByTheFiguresTheyWrite(t *testing.T) {
	for _, pal := range []Palette{DefaultPalette(nil), flatPalette()} {
		columns := rimColumns(AllLabels(), pal)
		if len(columns) != 3 {
			t.Fatalf("a chart asked of every column writes %d of them", len(columns))
		}
		// 旋转字径向占高，列间距应小于直立字宽。
		sizes := make([][2]float32, len(columns))
		for i, col := range columns {
			sizes[i][0], sizes[i][1] = rimFigureSize(col.marks, pal)
		}
		for i := 1; i < len(columns); i++ {
			gap := columns[i].at - columns[i-1].at
			if need := sizes[i][1] + sizes[i-1][1]; gap > need {
				t.Errorf("column %d stands %v past column %d, more than the %v of their two heights", i, gap, i-1, need)
			}
			if gap >= sizes[i][0] {
				t.Errorf("column %d is %v past column %d, a figure's %v width: the numbers are standing, not turned", i, gap, i-1, sizes[i][0])
			}
		}
		against := disk{CX: 10000, CY: 10000, R: 10000}
		figures := rimFigures(columns, pal, against)
		for i := range figures {
			for j := i + 1; j < len(figures); j++ {
				a, b := figures[i], figures[j]
				if a.column == b.column {
					continue
				}
				if figuresClash(a, b) {
					t.Errorf("at SmallSize %v, %q of column %d and %q of column %d cover one place: %v apart in radius, %v in angle",
						pal.SmallSize, a.label, a.column, b.label, b.column, abs(a.radius-b.radius), math.Abs(a.angle-b.angle))
				}
			}
		}
	}
	// 列顺序同印刷图；单列时贴最外缘。
	if one := rimColumns(Labels{RimDegrees: true}, DefaultPalette(nil)); len(one) != 1 {
		t.Errorf("a chart asked of one column writes %d of them", len(one))
	} else if !(one[0].at < rimColumns(AllLabels(), DefaultPalette(nil))[2].at) {
		t.Error("the degrees alone are written further out than the three of them")
	}
}

// figuresClash 判断两 rim 数字区域是否重叠（旋转字径向高、切向宽）。
func figuresClash(a, b rimFigure) bool {
	if abs(a.radius-b.radius)*2 >= a.h+b.h {
		return false
	}
	d := math.Mod(a.angle-b.angle, 2*math.Pi)
	if d > math.Pi {
		d -= 2 * math.Pi
	} else if d < -math.Pi {
		d += 2 * math.Pi
	}
	arc := math.Abs(d) * float64((a.radius+b.radius)/2)
	return arc*2 < float64(a.w+b.w)
}

// rimExtent 返回旋转字在页面上外接盒的半宽半高。
func rimExtent(f rimFigure, d disk) (float32, float32) {
	phi := f.angle - d.rot
	c, s := math.Abs(math.Cos(phi)), math.Abs(math.Sin(phi))
	return float32(c)*f.h/2 + float32(s)*f.w/2, float32(s)*f.h/2 + float32(c)*f.w/2
}

// TestRimFiguresAreNeverTurnedUpsideDown 缘数字经 rimTurn 不倒置、不倒读。
func TestRimFiguresAreNeverTurnedUpsideDown(t *testing.T) {
	for _, rot := range []float64{0, math.Pi / 2, -math.Pi / 3} {
		for i := range 360 {
			angle := float64(i) * math.Pi / 180
			deg := float64(rimTurn(angle, rot)) * math.Pi / 180
			if math.Cos(deg) < -1e-6 {
				t.Errorf("at %v degrees of the rim, with the disk turned %v, a figure is turned %v and reads backwards",
					i, rot*180/math.Pi, deg*180/math.Pi)
			}
		}
	}
}

func TestNoTwoRimFiguresAreWrittenOverEachOther(t *testing.T) {
	pal := DefaultPalette(nil)
	columns := rimColumns(AllLabels(), pal)
	room := rimRoom(pal, AllLabels())
	d := diskFor(ui.Rect{W: 640, H: 640}, room)
	if d.R <= 0 {
		t.Fatal("a box of 640 leaves no disk at all")
	}
	figures := rimFigures(columns, pal, d)
	if len(figures) != 136 {
		t.Errorf("the graduated rim writes %d figures, fifty of each wavelength and thirty-six degrees", len(figures))
	}
	for i := range figures {
		a := figures[i]
		// 须在盘面外侧，勿压住网格。
		if a.radius-a.h/2 < d.R {
			t.Errorf("%q is laid out inside the chart's edge", a.label)
		}
		// 整体外接盒须在 rimRoom 内，旋转角改变页面包络。
		hx, hy := rimExtent(a, d)
		if a.x-hx < 0 || a.x+hx > 640 || a.y-hy < 0 || a.y+hy > 640 {
			t.Errorf("%q is laid out over the box: %v wide at %v,%v", a.label, 2*hx, a.x, a.y)
		}
		for j := i + 1; j < len(figures); j++ {
			b := figures[j]
			if figuresClash(a, b) {
				t.Errorf("%q of column %d and %q of column %d are written over one another at %v,%v and %v,%v",
					a.label, a.column, b.label, b.column, a.x, a.y, b.x, b.y)
			}
		}
	}
	// 收口圆为最外绘制物，须完整落在盒内。
	if reach := d.R + rimBezel(columns, pal); reach > 320 {
		t.Errorf("the enclosing circle stands at %v, past the %v the box gives up", reach, 320)
	}
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// TestRimClosesItsGraduationWithACircle 刻度带以圆收口，在最窄四向检刻度色。
func TestRimClosesItsGraduationWithACircle(t *testing.T) {
	pal := flatPalette()
	labels := Labels{Rings: true, RimLoad: true, RimDegrees: true}
	tt := uitest.Open(t, func() {
		Chart(Props{Labels: labels, Palette: &pal, Label: "Feeder"})
	}, 400, 400)
	tt.Frame()
	img := tt.Image()
	white := s.RGB(255, 255, 255)
	d := diskFor(ui.Rect{W: 400, H: 400}, rimRoom(pal, labels))
	if d.R <= 0 {
		t.Fatal("a box of 400 leaves no disk at all")
	}
	at := int(d.R + rimBezel(rimColumns(labels, pal), pal))
	cx, cy := int(d.CX), int(d.CY)
	for _, place := range [][2]int{{cx + at, cy}, {cx - at, cy}, {cx, cy - at}, {cx, cy + at}} {
		if n := paintedBlend(img, place[0]-3, place[1]-3, 7, 7, pal.Tick, white); n == 0 {
			t.Errorf("no scale colour crosses %v, where the circle enclosing the graduation is drawn", place)
		}
	}
	// 收口圆内侧不应再有一圈刻度色。
	if n := paintedBlend(img, cx+at-14, cy-3, 10, 7, pal.Tick, white); n > 0 {
		t.Errorf("%d pixels of scale colour stand inside the enclosing circle", n)
	}
	quiet(t, tt)

}

// hasColumn 判断 less 的 rim 列是否均为 more 的子集。
func hasColumn(less, more Labels) bool {
	for _, on := range []func(Labels) bool{
		func(l Labels) bool { return l.Rings },
		func(l Labels) bool { return l.RimLoad },
		func(l Labels) bool { return l.RimDegrees },
	} {
		if on(less) && !on(more) {
			return false
		}
	}
	return true
}
