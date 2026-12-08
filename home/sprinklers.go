package home

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Zone is one sprinkler zone and its run length.
type Zone struct {
	Name    string
	Minutes int
}

// SprinklersOptions word the zones; Run and Stop take the name.
type SprinklersOptions struct{ Title, Run, Stop, Length, Left string }

// Sprinklers runs one zone with a countdown; cue Toggle.
func Sprinklers(zones []Zone, running *string, o SprinklersOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Sprinklers")
	def(&o.Run, "Run %s")
	def(&o.Stop, "Stop %s")
	def(&o.Length, "%d min")
	def(&o.Left, "%s left")
	names := make([]string, len(zones))
	for i, z := range zones {
		if z.Minutes < 1 || z.Minutes > 120 {
			panic(fmt.Sprintf("home: Sprinklers zone %q needs 1 to 120 minutes", z.Name))
		}
		names[i] = z.Name
	}
	if len(zones) == 0 || running == nil || *running != "" && !slices.Contains(names, *running) {
		panic(fmt.Sprintf("home: Sprinklers %q needs zones and a running name among them", o.Title))
	}
	unique("Sprinklers", names)
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	// runningSig mirrors *running; endSig is when the running zone stops.
	// One poll tick keeps both in step with the host and retires a finished run,
	// so an outside write to *running shows up within a frame without ui.Watch lag.
	runningSig := ui.NewSignal(*running)
	now := c.Now()
	end := time.Time{}
	if *running != "" {
		end = now.Add(time.Duration(zones[slices.Index(names, *running)].Minutes) * time.Minute)
	}
	endSig := ui.NewSignal(end)
	// writes from the component still land back on the host pointer
	ui.Watch(runningSig.Get, func(v, _ string) { *running = v })
	// left is the running zone's remaining whole seconds, refreshed by the poll.
	left := ui.NewSignal(int64(0))
	var tick func()
	tick = func() {
		if v := *running; v != runningSig.Peek() {
			runningSig.Set(v)
			if v == "" {
				endSig.Set(time.Time{})
			} else {
				endSig.Set(c.Now().Add(time.Duration(zones[slices.Index(names, v)].Minutes) * time.Minute))
			}
		}
		if e := endSig.Peek(); !e.IsZero() {
			// left is the run's remaining whole seconds; the poll wakes the
			// readouts exactly when a second drops, so a mount or a test never
			// sees a stale countdown because a free-running tick missed the
			// boundary. The text still reads c.Now() itself for the instant value.
			l := remaining(e, c.Now())
			if l != left.Peek() {
				left.Set(l)
			}
			if l == 0 {
				runningSig.Set("")
				endSig.Set(time.Time{})
				root.SetChanged()
				kit.Log("Sprinklers", "finished", "zone", slices.Index(names, *running))
			}
		}
		c.After(16*time.Millisecond, tick)
	}
	c.After(16*time.Millisecond, tick)
	root.Children(func() {
		kit.CardHead("sprout", o.Title, nil)
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5), 0))
		list.Children(func() {
			for i, z := range zones {
				on := func() bool { return runningSig.Get() == z.Name }
				row := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2.5), t.Space(3))).Role(ui.RoleListItem).Key(strconv.Quote(z.Name))
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.Accent, 0.06*unit(on())) }, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						tile("droplets", s.Palette.Accent, t.Space(9), on)
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
							ui.Text(z.Name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							kit.Numeric(func() string {
								if on() {
									// left wakes this binding each whole second the run loses
									_ = left.Get()
									l := remaining(endSig.Get(), c.Now())
									return fmt.Sprintf(o.Left, fmt.Sprintf("%d:%02d", l/60, l%60))
								}
								return fmt.Sprintf(o.Length, z.Minutes)
							}).Style(s.FontSize(t.Rem(0.72)), s.TextColor(ui.AnimateColorTo(func() s.Color {
								return t.TextMuted.Mix(t.Accent, unit(on()))
							}, ui.Snappy).Get), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)).
								ContentTransition(ui.ContentTransition{Numeric: true}).Key("meta")
						})
						b := kit.Press(ui.ButtonBase().Style(s.NoShrink(true), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.
							Border))).Key("act")
						b.Label(func() string {
							if on() {
								return fmt.Sprintf(o.Stop, z.Name)
							}
							return fmt.Sprintf(o.Run, z.Name)
						})
						hover := wireHover(b)
						b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
							return t.Background.Mix(t.SurfaceHover, unit(hover.Get())).Mix(t.Accent, unit(on()))
						}, ui.Snappy).Get))
						b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.AccentText, unit(on())) }, ui.Snappy).Get))
						b.Children(func() {
							ui.Icon(func() *ui.SVG {
								if on() {
									return icon.Must("square")
								}
								return icon.Must("play")
							}).Style(s.Width(14), s.Height(14), s.NoShrink(true)).ContentTransition(ui.ContentTransition{}).Key("actmark")
						})
						b.OnClick(func() {
							if on() {
								runningSig.Set("")
								endSig.Set(time.Time{})
							} else {
								runningSig.Set(z.Name)
								endSig.Set(c.Now().Add(time.Duration(z.Minutes) * time.Minute))
							}
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("Sprinklers", "run", "zone", i, "on", runningSig.Peek() == z.Name)
						})
					})
					// the progress meter only rides along with the running zone
					ui.Dynamic(func() {
						if runningSig.Get() != z.Name {
							return
						}
						_ = left.Get()
						meter(func() float64 {
							return float64(remaining(endSig.Get(), c.Now())) / float64(z.Minutes*60)
						}, s.Palette.Accent)
					})
				})
			}
		})
	})
	return root
}
