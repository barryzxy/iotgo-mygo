package flow

import (
	"fmt"
	"strings"
)

// 手绘画面有两种一眼看不出的差错：本应水平的管离开台架几单位自成缓坡；
// 并排放的框叠在一起。皆不违法——Validate 放行，故意斜线也合法——故以 finding 而非 error 回报，
// 供审阅画面者：报告面板、构建或人眼。
//
// 仅微小偏差计入。落九十单位是设计如此；落五是手滑，差别即审查意义。

// findingSlack 是两端口可相隔仍算手滑而非故意斜线的距离。
const findingSlack = 8

// FindingKind 是值得人眼关注的一类画面问题。
type FindingKind int

const (
	// FindingSlantHoriz 为两侧端口台架不在同一中线上的管，致管线倾斜。
	FindingSlantHoriz FindingKind = iota
	// FindingSlantVert 为上下端口中心未对齐的引线。
	FindingSlantVert
	// FindingOverlap 为两节点部分重叠。
	FindingOverlap
)

// String 为日志与测试命名 finding。
func (k FindingKind) String() string {
	switch k {
	case FindingSlantHoriz:
		return "slant"
	case FindingSlantVert:
		return "vertical slant"
	case FindingOverlap:
		return "overlap"
	}
	return "finding"
}

// Finding 是一条值得查看的事项，以数据表述：涉及谁、差多少，
// 展示方可自定措辞。
type Finding struct {
	Kind FindingKind
	// Nodes 为涉及的节点 ID；Link 为连接它们的连线，纯重叠为空。
	Nodes []string
	Link  string
	// Delta 为偏差量（画面单位）：倾斜为两中线差，重叠为较小框被覆比例 0–1。
	Delta float32
}

// String 为日志或测试失败的一行表述。
func (f Finding) String() string {
	switch f.Kind {
	case FindingOverlap:
		return fmt.Sprintf("nodes %s cover %.0f%% of each other", strings.Join(f.Nodes, " and "), f.Delta*100)
	}
	return fmt.Sprintf("%s %s between %s is off by %.1f units", f.Link, f.Kind, strings.Join(f.Nodes, " and "), f.Delta)
}

// Lint 报告画面观感而非合法性：不返回 error，因这些 finding 不阻止绘制。
// 应先由 Validate 排查硬性错误。
func (d *Doc) Lint() []Finding {
	var out []Finding
	out = append(out, d.slants()...)
	return append(out, d.overlaps()...)
}

// slants 找出本应水平却不平的引线。仅看两端在节点侧面的直线引线：经 via 或轴向路由本就走折线；
// 连到画布点的引线无自有中线。
func (d *Doc) slants() []Finding {
	var out []Finding
	for _, l := range d.Links {
		if l.Route != RouteStraight || len(l.Via) > 0 {
			continue
		}
		from, fromSide, ok1 := resolvePort(d, l.From)
		to, toSide, ok2 := resolvePort(d, l.To)
		if !ok1 || !ok2 {
			continue
		}
		horizontal := isSide(fromSide, SideLeft, SideRight) && isSide(toSide, SideLeft, SideRight)
		vertical := isSide(fromSide, SideTop, SideBottom) && isSide(toSide, SideTop, SideBottom)
		if !horizontal && !vertical {
			continue
		}
		delta := from.Y - to.Y
		kind := FindingSlantHoriz
		if vertical {
			delta, kind = from.X-to.X, FindingSlantVert
		}
		if delta < 0 {
			delta = -delta
		}
		if delta == 0 || delta > findingSlack {
			continue
		}
		out = append(out, Finding{
			Kind:  kind,
			Nodes: []string{l.From.Node, l.To.Node},
			Link:  linkName(l),
			Delta: delta,
		})
	}
	return out
}

// overlaps 找出叠画的节点。组的框两侧均排除：其意义正是框住内部。
func (d *Doc) overlaps() []Finding {
	nodes := d.VisibleNodes()
	boxes := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		if n.Shape != ShapeGroup {
			boxes = append(boxes, n)
		}
	}
	var out []Finding
	for i, a := range boxes {
		for _, b := range boxes[i+1:] {
			share := cover(a.Box, b.Box)
			if share <= 0.25 {
				continue
			}
			out = append(out, Finding{
				Kind:  FindingOverlap,
				Nodes: []string{a.ID, b.ID},
				Delta: share,
			})
		}
	}
	return out
}

// cover 是较小框被另一框覆盖的比例 0–1。仅边相触不算覆盖。
func cover(a, b Box) float32 {
	x0 := max(a.X, b.X)
	y0 := max(a.Y, b.Y)
	x1 := min(a.Right(), b.Right())
	y1 := min(a.Bottom(), b.Bottom())
	if x1 <= x0 || y1 <= y0 {
		return 0
	}
	small := min(a.W*a.H, b.W*b.H)
	if small <= 0 {
		return 0
	}
	return (x1 - x0) * (y1 - y0) / small
}

// isSide 报告端口是否在所列侧面之一。
func isSide(s Side, of ...Side) bool {
	for _, want := range of {
		if s == want {
			return true
		}
	}
	return false
}

// linkName 供 finding 指向连线：作者给的 ID，或无则两端名。
func linkName(l Link) string {
	if l.ID != "" {
		return fmt.Sprintf("link %q", l.ID)
	}
	return fmt.Sprintf("lead %s->%s", l.From.Node, l.To.Node)
}
