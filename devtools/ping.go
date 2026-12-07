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
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("activity", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(2), t.Space(3)))
		list.Children(func() {
			for i, h := range hosts {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(h.Name)
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Padding(t.Space(1.5), 0))
				kit.Stagger(list, row, i).Children(func() { pingRow(h, o) })
			}
		})
	})
	return root
}

// pingRow is one host's summary and dots.
func pingRow(h PingHost, o PingOptions) {
	c := ui.Current()
	t := c.Theme()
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
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(rttInk(t, avg)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Avg, took(avg))).Style(style.Font("monospace"), style.FontSize(t.Rem(0.72)), style.TextColor(rttInk(t, avg)), style.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		}
		if lost > 0 {
			pct := math.Max(1, math.Round(float64(lost)/float64(len(h.Samples))*100))
			kit.Chip(fmt.Sprintf(o.Loss, strconv.FormatFloat(min(pct, 99), 'f', 0, 64)), style.Palette.Warning)
		}
	})
	size, gap := t.Space(2.5), t.Space(1)
	// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	dots := ui.Row().Style(style.Width(style.Fill), style.Gap(gap), style.Align(style.Center), style.Height(size))
	w := dots.LayoutBounds().W
	kit.Settle(dots, []float32{w}, func() []float32 { return []float32{dots.LayoutBounds().W} })
	fit := min(len(h.Samples), int((w+gap)/(size+gap)))
	first := len(h.Samples) - fit
	dots.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i := first; i < len(h.Samples); i++ {
			s := h.Samples[i]
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(h.Seq - len(h.Samples) + i)
			d := ui.Box().Size(size, size).Style(style.NoShrink(true), style.Radius(999))
			if s.Lost {
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				d.Border(t.Space(0.5), style.Palette.Danger)
			} else {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				d.Background(rttInk(t, s.RTT))
			}
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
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
