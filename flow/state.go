package flow

import (
	"fmt"
	"strings"
	"time"
)

// Quality 表示值可信程度，以数字表述：库不知点表，也不问应用为何如此标记。
// 数值与应用 point 包写入顺序一致，适配器只复制一字段即可。
const (
	QualityGood uint8 = iota
	QualityUncertain
	QualityBad
	QualityForced
	QualityMasked
)

// marks 报告品质是否值得屏上徽章：良好无需，不确定以半透明自述。
func marks(q uint8) bool {
	switch q {
	case QualityBad, QualityForced, QualityMasked:
		return true
	}
	return false
}

// qualityWord 为带标记品质的自述文案，供节点可访问描述。措辞来自应用，经 withDefaults 回退库内英文。
func qualityWord(q uint8, l Labels) string {
	switch q {
	case QualityForced:
		return l.Forced
	case QualityMasked:
		return l.Masked
	case QualityBad:
		return l.NoData
	}
	return ""
}

// Value 是某时刻 tag 的答复：待绘制状态、待显数字与文字、以及是否值得显示。
type Value struct {
	State  State
	Number float64
	Text   string
	Valid  bool
	// Quality 表示该值可信多少，取上列常数。画面标记需标者而非隐藏。
	Quality uint8
	// Updated 为源上次更新时刻；早于视图 stale 时间的值视为无值。
	Updated time.Time
}

// Resolver 回答单个 tag。画面不知协议：轮询设备或接平台推送的应用在此注册 tag。
type Resolver func(tag string) (Value, bool)

// Snapshot 为自推送数据源所用：应用写入新值、唤醒窗口，画面构建时读取。未列 tag 退回 Resolver。
type Snapshot map[string]Value

// values 在每次构建时为画面数据源查 tag：draw 回调一帧可多次且不得回调应用，同一 tag 两行只问一次。
type values struct {
	resolver Resolver
	snapshot Snapshot
	stale    time.Duration
	now      time.Time
	cache    map[string]Value
}

func newData(r Resolver, s Snapshot, stale time.Duration, now time.Time) *values {
	return &values{resolver: r, snapshot: s, stale: stale, now: now, cache: map[string]Value{}}
}

// value 为 tag 所答，或空 tag、无源、自报无效、已陈旧时皆无答。皆回 unknown 灰，不同于测得关闭。
func (v *values) value(tag string) Value {
	if tag == "" {
		return Value{}
	}
	if got, ok := v.cache[tag]; ok {
		return got
	}
	got := Value{State: StateUnknown, Quality: QualityBad}
	if val, ok := v.snapshot[tag]; ok {
		got = val
	} else if v.resolver != nil {
		if val, ok := v.resolver(tag); ok {
			got = val
		}
	}
	if !got.Valid || (v.stale > 0 && !got.Updated.IsZero() && v.now.Sub(got.Updated) > v.stale) {
		// 无可显内容，原因记入 quality：途中变陈旧与源未答同等标记。
		got = Value{State: StateUnknown, Quality: QualityBad}
	}
	v.cache[tag] = got
	return got
}

// live 报告管是否运行：无自有 tag 则以 Flow 作答；有则由 tag 决定。
func (v *values) live(l Link) bool {
	if l.Tag == "" {
		return l.Flow != FlowNone
	}
	switch v.value(l.Tag).State {
	case StateOff, StateUnknown:
		return false
	}
	return true
}

// linkState 为管线报告的条件并着色：其 tag，或无 tag 而在运行（表示无故障而非有故障）。
func (v *values) linkState(l Link) State {
	if l.Tag == "" {
		return StateUnknown
	}
	return stateOf(v.value(l.Tag))
}

// stateOf 为值所显示的状态：无自有 state 仍可说在否，由数字或文字决定。
func stateOf(val Value) State {
	if val.State != StateUnknown {
		return val.State
	}
	if !val.Valid {
		return StateUnknown
	}
	return StateOn
}

// number 按行 format 与 unit 打印值。builder 建屏已检 format；手写屏若用数字无法满足的动词则显示破折号而非屏中格式化错误。
func number(val Value, format, unit string) string {
	if !val.Valid {
		return "--"
	}
	if format == "" {
		format = "%.1f"
	}
	out := fmt.Sprintf(format, val.Number)
	if strings.Contains(out, "%!") {
		return "--"
	}
	if unit != "" {
		out += " " + unit
	}
	return out
}

// summary 为节点可访问描述中的状态摘要，来自节点 tag 与各行的状态。
func summary(own State, rows []State) string { return worstState(own, rows).String() }

// worstState 为节点显示的状态：任一报警或故障优先，其次自有状态，再取首行非 unknown。
func worstState(own State, rows []State) State {
	if own == StateAlarm || own == StateFault {
		return own
	}
	for _, st := range rows {
		if st == StateAlarm || st == StateFault {
			return st
		}
	}
	if own != StateUnknown {
		return own
	}
	for _, st := range rows {
		if st != StateUnknown {
			return st
		}
	}
	return StateUnknown
}
