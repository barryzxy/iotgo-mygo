package smithchart

import (
	"math"
	"time"
)

// ValidLoadZ 判断归一化阻抗是否为图表可显示、可匹配的被动负载：在单位圆盘内且电阻为正。
func ValidLoadZ(z Z) bool {
	return InsideUnitDisk(z) && z.R > 0
}

// Trail 为实时数据保留近期图表位置。会丢弃过近或过密的重复点，
// 并限制长度，避免长时间运行画成一片实色。
type Trail struct {
	// Max 保留的点数；为零则用 trailDefaultMax。
	Max int
	// MinGap 再保留样本前 |Δz| 的最小间隔；为零用默认。
	MinGap float64
	// MinInterval 同一点上两次样本的最短间隔；为零则为一秒。
	MinInterval time.Duration

	pts []Z
	at  time.Time
}

const (
	trailDefaultMax      = 240
	trailDefaultMinGap   = 0.008
	trailDefaultInterval = time.Second
)

func (t *Trail) limits() (max int, gap float64, every time.Duration) {
	max, gap, every = trailDefaultMax, trailDefaultMinGap, trailDefaultInterval
	if t.Max > 0 {
		max = t.Max
	}
	if t.MinGap > 0 {
		gap = t.MinGap
	}
	if t.MinInterval > 0 {
		every = t.MinInterval
	}
	return max, gap, every
}

// Append 尝试在 at 记录 z。返回轨迹是否变长。
func (t *Trail) Append(z Z, at time.Time) bool {
	if !ValidLoadZ(z) {
		return false
	}
	_, gap, every := t.limits()
	if len(t.pts) > 0 {
		last := t.pts[len(t.pts)-1]
		if math.Hypot(z.R-last.R, z.X-last.X) < gap && at.Sub(t.at) < every {
			return false
		}
	}
	t.pts = append(t.pts, z)
	t.at = at
	max, _, _ := t.limits()
	if len(t.pts) > max {
		t.pts = append([]Z(nil), t.pts[len(t.pts)-max:]...)
	}
	return true
}

// Clear 丢弃全部样本。
func (t *Trail) Clear() {
	t.pts, t.at = nil, time.Time{}
}

// Len 返回当前持有的样本数。
func (t *Trail) Len() int { return len(t.pts) }

// Points 返回可用于绘迹线的有效样本副本。少于两个有效点则返回 nil。
func (t *Trail) Points() []Z {
	if len(t.pts) < 2 {
		return nil
	}
	out := make([]Z, 0, len(t.pts))
	for _, z := range t.pts {
		if ValidLoadZ(z) {
			out = append(out, z)
		}
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

// TrailTrace 用 palette 迹线墨色贯穿 trail 点连成扫掠线。
func TrailTrace(points []Z, pal Palette) Trace {
	if len(points) < 2 {
		return Trace{}
	}
	return Trace{Points: append([]Z(nil), points...), Color: pal.Trace}
}
