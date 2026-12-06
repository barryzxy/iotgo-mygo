package flow

import (
	"fmt"
	"strings"
	"time"
)

// Quality is how much of a value is worth believing, said as a number: the
// library knows nothing of point tables and never asks why an app marks a
// reading the way it does. The numbers are the ones the app's point package
// writes, in the same order, so an adapter only copies one field across.
const (
	QualityGood uint8 = iota
	QualityUncertain
	QualityBad
	QualityForced
	QualityMasked
)

// marks reports whether a quality is worth a badge on the screen: good
// needs none, and an uncertain one says itself by being see-through.
func marks(q uint8) bool {
	switch q {
	case QualityBad, QualityForced, QualityMasked:
		return true
	}
	return false
}

// qualityWord is what a marked quality says about itself, for a node's
// accessible description. The words are the app's, fallen back on the
// library's own English by withDefaults.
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

// Value is what a tag says at one moment:
// a state to paint, a number and a
// word to show, and whether any of it is worth showing.
type Value struct {
	State  State
	Number float64
	Text   string
	Valid  bool
	// Quality is how much of this value to believe, of the numbers above.
	// A screen marks the ones that need marking rather than hiding them.
	Quality uint8
	// Updated is when the source last said this; a value older than the
	// view's stale time reads as no value at all.
	Updated time.Time
}

// Resolver answers for one tag. A screen knows no protocol: the app that
// polls its devices, or takes pushes from a platform, is what registers
// tags here.
type Resolver func(tag string) (Value, bool)

// Snapshot is what a source of its own pushes instead of being asked: the
// app writes the new values, wakes its window, and the screen reads them as
// it builds. Tags it does not mention fall back to the resolver.
type Snapshot map[string]Value

// values asks a screen's data source for its tags, once a build: a draw
// callback runs more than once a frame and must not call out to the app,
// and the same tag behind two rows is asked once.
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

// value is what a tag says, or none of
// it when the tag is empty, no source
// answers it, it says itself invalid, or it has gone stale. All of those
// come back unknown and grey, which is not the same as a thing measured to
// be off.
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
		// Nothing to show, and the reason is written down as a quality: a
		// value that went stale on the way is marked the same way one the
		// source said nothing about is.
		got = Value{State: StateUnknown, Quality: QualityBad}
	}
	v.cache[tag] = got
	return got
}

// live reports whether a pipe runs: with no tag of its own, its flow is
// its answer; with one, the tag says.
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

// linkState is the condition a pipe reports, which colors it: its tag's,
// or running with no tag of its own, which says nothing is wrong rather
// than that something is.
func (v *values) linkState(l Link) State {
	if l.Tag == "" {
		return StateUnknown
	}
	return stateOf(v.value(l.Tag))
}

// stateOf is the state a value shows in:
// a value with no state of its own
// still says whether it is there, and its number or word decides.
func stateOf(val Value) State {
	if val.State != StateUnknown {
		return val.State
	}
	if !val.Valid {
		return StateUnknown
	}
	return StateOn
}

// number prints a value by a row's format and unit. A screen built with
// the builder has its format checked already; one filled in by hand may
// still ask for a verb a number cannot answer, and that shows as a dash
// rather than the formatter's complaint in the middle of the screen.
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

// summary is what a node's accessibility description says about its state,
// from the states its own tag and its rows report.
func summary(own State, rows []State) string { return worstState(own, rows).String() }

// worstState is the state a node shows in: an alarm or a fault anywhere in
// it comes first, then its own state, then the first of its rows'.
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
