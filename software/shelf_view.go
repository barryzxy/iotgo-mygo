package software

// The shelf's drawing. It shows what the release service hosts and, under each
// release, the files that can be taken from it - the two presses being Download
// (land the file) and Install (land it and hand it to the system).
//
// Every figure on the page is the service's own: the download counts, the sizes,
// the digests and the version marked current. Nothing here adds up, rounds or
// compares a number the platform could report differently, because a shelf that
// invented a figure would have to be believed about it.
//
// The window stays the host's, so this file stops at the page: no title, no size,
// no theme, no toast placement. A host passes Page as its window's Content.

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// filterWidth is how wide the platform picker is held. A toolbar row is read left
// to right and the page has to keep its body, so the box takes a fixed width
// rather than the room a growing box would take in a row this short.
const filterWidth = 190

// Page draws the shelf's whole content. It is a drawing function rather than a
// value, the way every view in this library is: pass it to a window's Content.
//
// It is wrapped in the rebuild signal so a post from a download goroutine
// re-assembles the page. The state lives in ordinary fields, which is only safe
// because each of them is written inside Options.Post - see Shelf.set.
func (sw *Shelf) Page() {
	// The split takes the first pane's width out of the shelf, and a shelf whose
	// width was never set - or was read back as zero from a host that stores the
	// column's size - would otherwise start collapsed and never show a name to
	// press. Normalised here rather than at each entry so every way of reaching the
	// page lands on the same column.
	if sw.aside <= 0 {
		sw.aside = asideDefault
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).
		Label(sw.w.WindowTitle).Key("software-shelf").Children(func() {
		ui.DynamicOn(sw.rev.Get, sw.split)
	})
}

// split lays the two columns out: the applications, then the stream under them.
func (sw *Shelf) split(int) {
	pane := layout.SplitPane(&sw.aside, sw.appPane, sw.detailPane)
	pane.Limits(ui.SplitLimits{FirstMin: 150, SecondMin: 420}).Reset(asideDefault)
	// The split is keyed by what it divides, so re-reading the stream hands back the
	// same split and keeps the width the operator dragged to.
	pane.Key("shelf-split")
	// The split brings its two panes and no size of its own, so it is told to take
	// the window rather than the room its content happens to need.
	pane.Style(s.Grow(1), s.MinHeight(0), s.Height(s.Fill))
}

// appPane is the shelf's left column: the whole platform, then every application
// the service hosts. The names are the service's and in the order it answered
// with, because that order is how it groups them and this page has no better
// opinion to offer. It is a column rather than a drop-down because the page has no
// pager: what you are looking at is worth seeing while you look, and a closed box
// says nothing about how much is behind it.
func (sw *Shelf) appPane() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(theme.Space(1)), s.MinHeight(0),
		s.Padding(theme.InsetBar.Pad())).Children(func() {
		line(sw.w.PlatformSoftware, 0.8, s.Palette.TextMuted, s.NoShrink(true))
		layout.ScrollArea(layout.ScrollAreaOptions{
			State: sw.listScroll,
			Pad:   s.Pad(0, theme.InsetBar.Pad(), 0, theme.InsetBar.Pad()),
			Gap:   theme.Space(0.5),
		}, func() {
			ui.Column().Style(s.Gap(theme.Space(0.5)), s.Width(s.Fill)).Children(func() {
				sw.appRow(allFilter, sw.w.AllApplications)
				for _, one := range sw.apps {
					sw.appRow(one.Name, one.Name)
				}
			})
		}).Key("shelf-apps").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
	})
}

// appRow is one name in that column. It is a real button rather than a clickable
// row because it is the page's main way of moving around: it has to take a tab
// stop, answer the keyboard, and be findable by name in the accessibility tree.
// The selected one is the only solid face in the column, so which release stream
// is on the right reads without a marker.
//
// The name is pushed to the column's left edge rather than centred in the button
// face. The column is read downward and then across into the releases, and a
// centred label lands at a distance that changes with the length of the name - the
// edge is the one place all of them can share. The face stays stretched: the hit
// area and the solid bar of the selected row are what tell a person where the
// column ends, and a name-sized button would move both with the name.
func (sw *Shelf) appRow(name, words string) {
	variant := button.ButtonGhost
	if sw.app == name {
		variant = button.ButtonSolid
	}
	btn := button.Button(words, button.ButtonOptions{Variant: variant, Full: true, Dense: true})
	btn.Style(s.Justify(s.Start))
	btn.Key("shelf-app-" + name)
	btn.OnClick(func() { sw.PickApp(name) })
}

// detailPane is the right half: what is selected, the one filter that still fits
// beside it, and the releases under both.
func (sw *Shelf) detailPane() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(theme.Space(2)),
		s.MinWidth(0), s.MinHeight(0), s.Padding(theme.InsetBar.Pad())).Children(func() {
		sw.toolbar()
		ui.Show(func() bool { return sw.err != "" }, func() { sw.notice(sw.err, s.Palette.Danger) })
		ui.Show(func() bool { return sw.msg != "" }, func() { sw.notice(sw.msg, s.Palette.Success) })
		ui.Show(func() bool { return sw.partial && !sw.loading }, func() {
			// The count read and the count published are two different numbers here, and
			// the page says so rather than letting a short list pass for the whole stream.
			// Not while the rounds are still turning: a stream being read is short of its
			// total every frame until the last one, and a warning that flashes through the
			// load says nothing the loading line does not already say.
			sw.notice(say(sw.w.PartialRead, len(sw.releases), sw.total), s.Palette.Warning)
		})
		layout.ScrollArea(layout.ScrollAreaOptions{
			State: sw.detailScroll,
			Pad:   s.Pad(0, 0, theme.InsetBar.Pad(), 0),
			Gap:   theme.Space(2),
		}, func() {
			// A first visit has nothing to keep, so it shows the skeleton; a refresh
			// keeps the old releases on screen while the stream is read again, because a
			// shelf that blinks to empty on every filter change reads as a broken one.
			ui.Show(func() bool { return sw.loading && len(sw.releases) == 0 }, func() {
				feedback.SkeletonText(4).Label(sw.w.Loading).Style(s.Width(s.Fill))
			}, func() {
				ui.Show(func() bool { return len(sw.releases) == 0 }, func() {
					sw.emptyState()
				}, func() {
					for _, rel := range sw.releases {
						sw.releaseCard(rel)
					}
				})
			})
		}).Key("shelf").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
		sw.countLine()
	})
}

// emptyState is the page with nothing on it, and the one press that can change
// that. The action is offered because both reasons the list can be empty - nothing
// published yet, a stream still being read - are answered by asking again.
func (sw *Shelf) emptyState() {
	root, act := feedback.EmptyState("cloud-download", sw.w.EmptyTitle, sw.emptyWords(), sw.w.Refresh)
	if act.Valid() {
		act.OnClick(func() { sw.Reload(true) })
	}
	_ = root
}

// countLine is the one figure the stream ends with. There is no pager under it:
// the stream is read to its end, so the count is a statement about what is above
// rather than a position inside something yet to come.
func (sw *Shelf) countLine() {
	ui.Row().Style(s.Gap(theme.Space(1.5)), s.Align(s.Center), s.Overflow(s.Clip), s.NoShrink(true)).Children(func() {
		line(say(sw.w.InAll, sw.total), 0.85, s.Palette.TextMuted, s.NoShrink(true))
		ui.Show(func() bool { return sw.loading }, func() {
			line(sw.w.Loading, 0.8, s.Palette.TextMuted)
		})
		ui.Box().Style(s.Grow(1))
	})
}

// toolbar is the right column's head: what is selected, the platform it is
// narrowed to, and the presses that re-read the stream or open the folder packages
// land in. The application filter is gone from here because the left column is
// that filter now. The controls live in one bordered block because loose in the
// column they would each be stacked at full height instead of read across.
func (sw *Shelf) toolbar() {
	ui.Column().Style(s.Gap(theme.Space(1)), s.NoShrink(true), s.Radius(theme.Radius(theme.RadiusMd)),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface),
		s.Padding(theme.InsetBar.Pad())).Children(func() {
		ui.Row().Style(s.Gap(theme.Space(1.5)), s.Align(s.Center), s.Overflow(s.Clip), s.Wrap(true),
			s.NoShrink(true)).Children(func() {
			// The name is the column's selection repeated, and it is the line that says
			// what the releases under it belong to once the left column has been scrolled
			// past.
			line(sw.appWord(), 0.9, s.Palette.Text, s.NoShrink(true), s.FontWeight(s.Bold))
			// The count is the service's, shown as it reported it: it publishes one per
			// application precisely because a page of the stream can only ever see part
			// of it.
			ui.Show(func() bool { return sw.downloads() > 0 }, func() {
				sw.badge(say(sw.w.DownloadsN, sw.downloads()), display.BadgeNeutral, "download")
			})
			ui.Box().Style(s.Grow(1))
			choice.Select(sw.w.AllPlatforms, choice.SelectOptions[string]{
				Items:    sw.targets(),
				Selected: &sw.target,
				Text:     sw.targetWord,
				Width:    filterWidth,
				Open:     sw.open,
				Changed:  func(string) { sw.PickTarget() },
			})
			ref := button.IconButton(sw.w.Refresh, "refresh-cw", button.IconButtonOptions{Flat: true, Dense: true})
			ref.Disabled(sw.loading)
			ref.OnClick(func() { sw.Reload(true) })
		})
		ui.Row().Style(s.Gap(theme.Space(1.5)), s.Align(s.Center), s.Overflow(s.Clip), s.NoShrink(true)).Children(func() {
			// The machine's own name is spelled out where the filter cannot reach: an
			// operator who has never seen "windows-amd64" is not helped by a drop-down
			// offering it, and this line is what makes that choice obvious.
			line(say(sw.w.ThisMachineAt, LocalTarget()), 0.8, s.Palette.TextMuted, s.NoShrink(true))
			// How old the shelf is, since it now opens from the last run's answer. It keeps
			// being said while the stream is read again: the figures above are still the old
			// ones until the answer lands, which is exactly when the age matters. The clock is
			// read untracked, because a build that followed the frame clock would rebuild the
			// toolbar every frame to move a number nobody watches.
			ui.Show(func() bool { return !sw.readAt.IsZero() }, func() {
				now := ui.Untrack(func() time.Time { return ui.Current().Now() })
				line(say(sw.w.LastRead, stamp(now, sw.readAt)), 0.8, s.Palette.TextMuted, s.NoShrink(true))
			})
			ui.Show(func() bool { return !sw.signedIn() }, func() {
				line(sw.w.SignInHint, 0.8, s.Palette.Warning)
			})
			ui.Box().Style(s.Grow(1))
			folder := button.Button(sw.w.PackageFolder, button.ButtonOptions{Variant: button.ButtonGhost, Icon: "folder-open"})
			folder.Style(s.Shrink(0))
			folder.OnClick(func() { sw.OpenFolder() })
		})
	})
}

// appWord is the picked application as the head line names it: the service's own
// name, or the word for "everything" while the column is on all applications.
func (sw *Shelf) appWord() string {
	if code := filterCode(sw.app); code != "" {
		return code
	}
	return sw.w.AllApplications
}

// targetWord names one platform choice. The filter's value is kept - the service's
// words are the platform names - with the two additions an operator needs to make
// the choice: what "no filter" means, and which row is this machine.
func (sw *Shelf) targetWord(v string) string {
	if v == allFilter {
		return sw.w.AllPlatforms
	}
	if v == LocalTarget() {
		return v + " · " + sw.w.ThisMachine
	}
	return v
}

// signedIn says whether to keep reminding the operator that some packages need a
// session. A shelf with no cloud at all says nothing about signing in: the missing
// readiness is what the notice already reported.
func (sw *Shelf) signedIn() bool {
	return sw.o.Cloud == nil || sw.o.Cloud.IsLoggedIn()
}

// notice is one sentence about the last round trip or the last package, on a wash
// of the colour that says which. As bare coloured text it reads as part of the card
// under it, so it gets its own surface.
func (sw *Shelf) notice(msg string, tone s.Color) {
	ui.Box().Style(s.AlignSelf(s.Stretch), s.Overflow(s.Clip), s.Radius(theme.Radius(theme.RadiusMd)),
		s.Background(tone.Alpha(0.12)), s.Padding(theme.InsetBadge.Pad())).Children(func() {
		line(msg, 0.85, tone)
	})
}

// badge is a pill that keeps its own width in a row. The library's Badge reports
// its cross-axis placement for itself; all that is added here is that a long count
// must not be the thing that gets squeezed.
func (sw *Shelf) badge(text string, variant display.BadgeVariant, glyph string) ui.Element {
	return display.Badge(text, display.BadgeOptions{Variant: variant, Icon: glyph}).Style(s.Shrink(0))
}

// line is a sentence of the page's small text, at the size given in ems of the
// theme's own base, so raising the interface font raises the shelf with it.
func line(text string, rem float32, color s.Color, extra ...s.Attr) ui.Element {
	e := ui.Text(text).Style(s.FontSize(theme.FontSize(rem)), s.TextColor(color))
	if len(extra) > 0 {
		e.Style(extra...)
	}
	return e
}

// count renders one download figure the way the host renders numbers.
func (sw *Shelf) count(n int64) string {
	if sw.o.FormatCount != nil {
		return sw.o.FormatCount(n)
	}
	return say("%d", n)
}
