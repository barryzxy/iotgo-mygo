package devtools

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PingSample is one round trip; Lost means no reply.
type PingSample struct {
	RTT  time.Duration
	Lost bool
}

// PingHost is one target; Seq counts every sample taken.
type PingHost struct {
	Name    string
	Seq     int
	Samples []PingSample
}

// PingOptions word the panel; Loss takes a percent.
type PingOptions struct{ Title, Avg, Loss, Down string }

// Ping shows recent latency as dots; new samples pop in.
func Ping(hosts []PingHost, o PingOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Ping")
	if len(hosts) == 0 {
		panic(fmt.Sprintf("devtools: Ping %q needs hosts", o.Title))
	}
	names := make([]string, len(hosts))
	for i, h := range hosts {
		if h.Seq < len(h.Samples) || len(h.Samples) > 120 {
			panic(fmt.Sprintf("devtools: Ping %q needs at most 120 samples and a count at least that", h.Name))
		}
		for _, s := range h.Samples {
			if s.RTT < 0 {
				panic(fmt.Sprintf("devtools: Ping %q has a negative round trip", h.Name))
			}
		}
		names[i] = h.Name
	}
	unique("Ping", names)
	def(&o.Avg, "%s avg")
	def(&o.Loss, "%s%% loss")
	def(&o.Down, "No replies")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("activity", o.Title, nil)
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(2), t.Space(3)))
		list.Children(func() {
			for i, h := range hosts {
				row := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Padding(t.Space(1.5), 0)).Key(h.Name)
				kit.Stagger(list, row, i).Children(func() { pingRow(h, o) })
			}
		})
	})
	return root
}

// pingRow is one host's summary and dots.
func pingRow(h PingHost, o PingOptions) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	var sum float64
	var slowest time.Duration
	got, lost := 0, 0
	for _, s := range h.Samples {
		if s.Lost {
			lost++
			continue
		}
		sum += float64(s.RTT)
		slowest = max(slowest, s.RTT)
		got++
	}
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
		ui.Text(h.Name).Style(style.Font("monospace"), style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
		if len(h.Samples) > 0 && got == 0 {
			kit.Chip(o.Down, style.Palette.Danger)
			return
		}
		if got > 0 {
			// The float mean may round past the slowest sample.
			avg := slowest
			if mean := sum / float64(got); mean < float64(slowest) {
				avg = time.Duration(mean)
			}
			kit.Numeric(fmt.Sprintf(o.Avg, took(avg))).Style(style.Font("monospace"), style.FontSize(t.Rem(0.72)), style.TextColor(rttInk(t, avg)), style.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		}
		if lost > 0 {
			pct := math.Max(1, math.Round(float64(lost)/float64(len(h.Samples))*100))
			kit.Chip(fmt.Sprintf(o.Loss, strconv.FormatFloat(min(pct, 99), 'f', 0, 64)), style.Palette.Warning)
		}
	})
	size, gap := t.Space(2.5), t.Space(1)
	dots := ui.Row().Style(style.Width(style.Fill), style.Gap(gap), style.Align(style.Center), style.Height(size))
	w := dots.LayoutBounds().W
	kit.Settle(dots, []float32{w}, func() []float32 { return []float32{dots.LayoutBounds().W} })
	fit := min(len(h.Samples), int((w+gap)/(size+gap)))
	first := len(h.Samples) - fit
	dots.Children(func() {
		for i := first; i < len(h.Samples); i++ {
			s := h.Samples[i]
			d := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Radius(999)).Key(h.Seq - len(h.Samples) + i)
			if s.Lost {
				d.Style(style.BorderWidth(t.Space(0.5)), style.BorderColor(style.Palette.Danger))
			} else {
				d.Style(style.Background(rttInk(t, s.RTT)))
			}
			kit.Arrive(d, style.Transform{Scale: 0.2}, 0)
		}
	})
}

// rttInk colors a round trip by speed.
func rttInk(t *ui.Theme, d time.Duration) style.Color {
	switch {
	case d < 80*time.Millisecond:
		return t.Success
	case d < 200*time.Millisecond:
		return t.Warning
	}
	return t.Danger
}
