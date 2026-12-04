// Package fuzzy scores subsequence matches in short strings.
package fuzzy

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// Item is one searchable entry.
type Item struct {
	Text  string
	Group string
	Bonus float64
}

// Hit is a matched item with score and bounds.
type Hit struct {
	Index int
	Score float64
	Bound []int
}

// Score matches query as a subsequence of text.
func Score(query, text string) (float64, []int, bool) {
	q := []rune(strings.ToLower(query))
	t := []rune(text)
	if len(q) == 0 {
		return 0, nil, true
	}
	if len(q) > len(t) {
		return 0, nil, false
	}
	score, bound := 0.0, make([]int, 0, len(q))
	prev, ti := -2, 0
	for _, qr := range q {
		found := -1
		for ; ti < len(t); ti++ {
			if unicode.ToLower(t[ti]) == qr {
				found, ti = ti, ti+1
				break
			}
		}
		if found < 0 {
			return 0, nil, false
		}
		score += bonus(found, prev, t)
		bound = append(bound, found)
		prev = found
	}
	return score, bound, true
}

// bonus scores a single matched rune at ti.
func bonus(ti, prev int, t []rune) float64 {
	b := 1.0
	switch {
	case prev == ti-1:
		b += 3.0 // consecutive run
	case wordStart(ti, t):
		b += 2.0 // word or camel boundary
	}
	if prev >= 0 {
		b -= 0.1 * float64(ti-prev-1) // gap penalty
	}
	if ti == 0 {
		b += 2.0
	}
	return b
}

// wordStart reports whether ti begins a word in t.
func wordStart(ti int, t []rune) bool {
	if ti == 0 {
		return true
	}
	prev := t[ti-1]
	if strings.ContainsRune(" _-.:/\\", prev) {
		return true
	}
	return unicode.IsLower(prev) && unicode.IsUpper(t[ti])
}

// Search ranks items by query; empty keeps order.
func Search(items []Item, query string) []Hit {
	hits := make([]Hit, 0, len(items))
	for i := range items {
		if strings.TrimSpace(query) == "" {
			hits = append(hits, Hit{Index: i, Score: items[i].Bonus})
			continue
		}
		s, bound, ok := Score(query, items[i].Text)
		if !ok {
			continue
		}
		hits = append(hits, Hit{Index: i, Score: s + items[i].Bonus, Bound: bound})
	}
	if strings.TrimSpace(query) != "" {
		slices.SortStableFunc(hits, func(a, b Hit) int {
			return cmp.Compare(b.Score, a.Score)
		})
		regroup(items, hits)
	}
	return hits
}

// regroup keeps equal groups contiguous, led by best hit.
func regroup(items []Item, hits []Hit) {
	order := make(map[string]int)
	for _, h := range hits {
		if g := items[h.Index].Group; g != "" {
			if _, ok := order[g]; !ok {
				order[g] = len(order)
			}
		}
	}
	if len(order) < 2 {
		return
	}
	slices.SortStableFunc(hits, func(a, b Hit) int {
		return cmp.Compare(order[items[a.Index].Group], order[items[b.Index].Group])
	})
}

// Recency boosts entries picked recently.
type Recency struct {
	tick int
	last map[string]int
}

// NewRecency makes an empty tracker.
func NewRecency() *Recency {
	return &Recency{last: map[string]int{}}
}

// Touch records that key was just chosen.
func (r *Recency) Touch(key string) {
	r.tick++
	r.last[key] = r.tick
}

// Bonus decays with distance from the last touch.
func (r *Recency) Bonus(key string) float64 {
	t, ok := r.last[key]
	if !ok {
		return 0
	}
	return 1.0 / float64(r.tick-t+1)
}
