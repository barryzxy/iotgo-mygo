package software

// This file is the shelf's state and its reads: what is on screen, and the
// round trips that put it there. Nothing here draws, and nothing here touches
// the operating system - the page is shelf_view.go, the bytes are take.go.
//
// The shape is deliberate. Every read goes out on a goroutine and lands through
// the host's Post, exactly as the host's own pages do, and the fields it writes
// back are ordinary struct fields behind one rebuild signal. A shelf is a
// catalogue of a few dozen cards: re-assembling the whole page when a download
// lands is cheaper than keeping a signal per figure in step with the others.

import (
	"encoding/json"
	"net/url"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Cloud is the slice of the release service a shelf uses. The host implements it
// over its own session, for two reasons: the library does not hold credentials,
// and a test has to be able to stand a shelf with two releases on it without a
// signed-in platform behind it.
//
// The reads answer with the service's own JSON rather than with these types
// because that keeps the parsing in one place - ParseApps and ParseCatalog - and
// a mirror of each wire struct in the host would be two lists of fields to keep
// in step.
//
// A host whose service is this platform's upgrade server does not have to write
// the four methods: NewPortal answers Cloud against a base address, a logged-in
// check and a token it is handed at the moment of sending. The interface stays the
// seam so a host with another kind of service - or a test - can still bring its own.
type Cloud interface {
	// IsLoggedIn says whether there is a session to offer for a package the
	// service guards. The reads work either way; a download does not.
	IsLoggedIn() bool
	// Apps is the applications the service hosts and their platforms.
	Apps() (json.RawMessage, error)
	// Catalog is one page of the release stream under the filters given.
	Catalog(app, target string, page, pageSize int) (json.RawMessage, error)
	// Ticket is a guarded package's address, bought with the session. Such a
	// package's catalogued address comes back empty, so this is the only way to it.
	Ticket(app string, id uint) (string, error)
}

// Options says where the shelf's world is: the service to read, the folder to
// write into, the thread to land results on, and the words to say in.
type Options struct {
	// Cloud may be nil - a shelf built before the host has a session is allowed
	// to stand up and to say so in words - but then Reload reports Words.NotReady
	// rather than panicking, because the window was opened on purpose.
	Cloud Cloud

	// Service is the release service's own origin, "https://host" and nothing
	// more. A package is fetched only when its address points there; see take.go.
	// An empty Service makes every take fail with the reason spelled out.
	Service string

	// PackagesDir is where a taken package is written. It is the host's because
	// the library has no opinion about where an application keeps its files, and
	// the folder is this app's own data directory rather than Downloads.
	PackagesDir func() string

	// CacheDir is where the shelf keeps the last answer it read, so the next run
	// opens showing a shelf while the same answer is asked for again in the
	// background - see cache.go. Left nil, the shelf remembers nothing: every open
	// waits on the service, which is what a host gets until it says where a file
	// may be written. The folder is the host's for the same reason PackagesDir is,
	// and it is a separate one, because a cache should not turn the folder an
	// operator opens to find their downloaded packages into a folder of JSON.
	CacheDir func() string

	// Post runs fn on the main thread. Every write to the shelf's fields happens
	// inside it, so the maps and slices need no lock.
	Post func(fn func())

	// Words are the page's strings; unset ones fall back to English.
	Words Words

	// FormatCount renders a download figure. Left nil, the shelf prints the
	// number bare; a host passes its translator's grouping so "12000" reads as
	// "12,000" or "1.2万" the way the rest of its pages do.
	FormatCount func(int64) string

	// Logf routes the reads that cost part of the page but not the page - a
	// failing application list, say - where the host keeps its logs. Left nil,
	// those are dropped: the shelf has no log of its own, and a library that
	// wrote to the standard logger would be deciding for the host.
	Logf func(format string, args ...any)

	// Launch hands a landed package to the operating system, which is what runs
	// an installer; Reveal shows a path in the file manager. Reveal goes to the
	// shell because the shell is what knows where this machine keeps its files.
	// Launch does not: on Linux the shell only knows what program was registered
	// for the extension, and a desktop without one answers about a missing
	// application instead of installing the file, so the default names the
	// package manager itself (see InstallPackage). On the other two systems the
	// shell is right, and an installer that wants to elevate asks the desktop and
	// not this process. Left nil they are filled in New; a host passes its own
	// when it wants to press Install in a test without a setup program starting
	// on the machine it runs on.
	Launch func(path string) error
	Reveal func(path string)
}

// progressEvery is how often a download in flight may wake the page. The bytes
// arrive far faster than a person reads a number, and a redraw per chunk would
// spend the frame budget rebuilding the shelf for a figure that moved by a few
// hundred kilobytes.
const progressEvery = 150 * time.Millisecond

// batch and batches are how the shelf reads a stream it does not page. The
// service answers with at most a hundred releases at a time - a larger pageSize
// is not honoured - so "show all of this application's releases" is a loop. The
// bound is there so a service that keeps answering with a full batch cannot hold
// the goroutine reading forever; past it the page says it stopped short.
const (
	batch   = 100
	batches = 10
)

// asideDefault is where the application column starts: the width a name like
// "iotgo-mqttbroker" fits without an ellipsis. The divider is there to be dragged.
const asideDefault = 196

// Shelf is one shelf window's worth of state. Build it with New on the main
// thread, hand Page to a window, and call Reload when the window opens.
type Shelf struct {
	o Options
	w Words

	// rev is the rebuild signal: every field below is read while the page is
	// assembled, so one Set re-assembles the whole of it.
	rev *ui.Signal[int]

	// open keeps the platform picker's popup open across a rebuild. It lives here
	// rather than being made per build so a press is not undone by the frame that
	// follows it.
	open *ui.Signal[bool]

	apps      []App
	releases  []Release
	siteTotal int64
	total     int64
	partial   bool
	loading   bool

	// busy is the artifact id being taken, zero when nothing is: one package at a
	// time, because two downloads in flight would be two half-written files with
	// the same names and one progress line that cannot say which moved.
	busy       uint
	done, size int64

	// err and msg are the last thing worth saying about the last round trip; the
	// page colours them danger and success respectively.
	err, msg string

	// readAt is when what is on screen was read: the service's own answer when one
	// landed, or the moment the remembered shelf was written when that is what the
	// page is showing. The head line says it, because a shelf that opens instantly
	// had better not look like a shelf that is current.
	readAt time.Time

	// cached is the file read off disk, kept for the window's life so turning the
	// filters does not read it again. See recall.
	cached *shelfCache

	// app and target are the two filters, held as the service spells them or as
	// allFilter.
	app, target string

	// targetIsDefault says the platform filter is still the shelf's own opening choice
	// rather than one the operator made. It is what lets a machine the service
	// publishes nothing for open onto the whole shelf instead of onto an empty page,
	// while a platform somebody picked by hand is never quietly taken away from them.
	targetIsDefault bool

	// notes remembers which release notes were opened; files, which packages this
	// run landed. Both are memory only, for the reasons given at their methods.
	notes map[uint]bool
	files map[uint]string

	// aside is the application column's width, read and written by the split.
	aside float32

	// The two scroll positions, so re-reading the stream does not throw the
	// operator back to the top of a page they had been reading down.
	listScroll, detailScroll *ui.ScrollState
}

// New takes the shelf's world in. It is not a ui.Element factory, so it does not
// follow the library's component signature rules - see the package comment for
// why it lives among them anyway.
func New(o Options) *Shelf {
	if o.Post == nil {
		panic("software: New needs Options.Post to land its reads on")
	}
	if o.PackagesDir == nil {
		panic("software: New needs Options.PackagesDir to write packages into")
	}
	if o.Launch == nil {
		o.Launch = InstallPackage
	}
	if o.Reveal == nil {
		o.Reveal = func(path string) { mygo.Shell.ShowItemInFolder(path) }
	}
	sw := &Shelf{
		o:    o,
		w:    o.Words.withDefaults(),
		rev:  ui.NewSignal(0),
		open: ui.NewSignal(false),
		app:  allFilter,
		// The window opens narrowed to the platform standing in front of it. A shelf
		// that listed every platform alike asks the operator to recognise "darwin-arm64"
		// as not-their-machine before they can see the software they can install, and the
		// releases for other systems were never the answer to the question they came with.
		// The drop-down still offers the no-filter choice and every other platform, and a
		// machine the service ships nothing for is widened back out by the read - see
		// Reload.
		target:          LocalTarget(),
		targetIsDefault: true,
		aside:           asideDefault,
		// The two scroll states are made with NewScrollState rather than taken as
		// zero values: a ScrollState carries reactive signals inside it, and a bare
		// &ui.ScrollState{} panics the first time a view tracks it.
		listScroll:   ui.NewScrollState(),
		detailScroll: ui.NewScrollState(),
	}
	return sw
}

// SetWords says the page in another set of words. Options.Words is copied once by
// New, so a host whose language changes while the shelf window is open has to hand
// the new set back here: the filters, the scroll places and the packages already
// landed stay where they are, and only what the page says changes. Words left empty
// fall back to the English defaults exactly as they do in New, so one the host has
// not translated reads as the English it is missing rather than as a leftover from
// the language before. Call it from the main thread, as with every other write the
// host makes.
func (sw *Shelf) SetWords(w Words) {
	sw.w = w.withDefaults()
	sw.bump()
}

// Reload asks the service for what the shelf shows. withApps is whether the
// application list has to come along: the left column is that list, so a picked
// platform only needs the releases, and asking each time would cost a round trip
// for something that has not moved.
//
// Nothing on the page is cleared first, and that is the whole trick: a shelf that
// already has an answer - from the last run's file, or from the read before this one -
// keeps showing it while the stream is read again, so a refresh costs a frame rather
// than a blank window. The first visit to a shelf with no file behind it is the only
// one that has to wait, and it says so in words.
//
// The filters are read once, before the goroutine: a page whose filters changed
// while the call was out would otherwise answer a question it no longer looks
// like it asked, and the figures on screen would be the old filters'.
func (sw *Shelf) Reload(withApps bool) {
	if sw.o.Cloud == nil {
		sw.set(func() { sw.err = sw.w.NotReady })
		return
	}
	if sw.loading {
		return
	}
	appCode, target := filterCode(sw.app), filterCode(sw.target)
	// wasDefault and known are read along with the filters for the same reason: they
	// decide whether this read may widen them, and all three belong to the main thread.
	// The list is taken as a snapshot, which is safe to read here because a new answer
	// replaces the slice rather than writing into the one already handed out.
	wasDefault, known := sw.targetIsDefault, sw.apps
	sw.set(func() { sw.loading, sw.err, sw.msg = true, "", "" })

	cloud := sw.o.Cloud
	go func() {
		// The remembered shelf goes up before a single byte is asked for, so the
		// window opens onto software rather than onto a spinner. It costs a disk read
		// on this goroutine and nothing on the frame.
		sw.restore(appCode, target, withApps)
		// at is when this answer was read, taken before the calls rather than after:
		// a shelf that took nine seconds to read was nine seconds fresher when the
		// operator asked for it, and the line under the releases is about that moment.
		at := time.Now()
		var apps []App
		var site int64
		if withApps {
			// A failing application list costs the left column, not the page: the
			// releases are what came to be read, and the column keeps whatever it
			// was last given.
			raw, err := cloud.Apps()
			if err == nil {
				apps, site, err = ParseApps(raw)
			}
			if err != nil {
				sw.logf("software shelf: reading the applications: %v", err)
			}
			// Up as soon as it lands, since the stream underneath still has rounds
			// to go: the column is what a person picks the next question from.
			if len(apps) > 0 {
				sw.set(func() { sw.apps, sw.siteTotal = apps, site })
			}
		}
		// The platform the window opened on is this machine, and nobody chose it. Where the
		// service publishes nothing for that machine the page would open onto an empty
		// shelf and be blamed on the network, so the default gives way to the whole stream
		// before the first round is asked for - one comparison against the list the filter
		// would have offered. That list is the one this read just brought back, or the one
		// the column is already showing when the read had no reason to ask again, which is
		// how pressing an application name is checked too. A platform somebody picked by
		// hand is left alone: an empty answer to a question they asked is the answer, and
		// targets() keeps it offered so they can see what they asked for.
		published := apps
		if len(published) == 0 {
			published = known
		}
		if target != "" && wasDefault && len(published) > 0 && !contains(TargetsFor(published, appCode), target) {
			target = ""
			sw.set(func() { sw.target, sw.targetIsDefault = allFilter, false })
			// The memory holds the whole stream, which is what the page is now asking for,
			// so it gets looked at again: recall keeps the file it already read, and
			// restore fills only what is still missing.
			sw.restore(appCode, target, withApps)
		}
		// The stream is read to its end rather than one page at a time, because
		// the page has no pager to turn. Each round asks for the next hundred
		// under the same filters, and the service's own total says when to stop.
		var (
			all     []Release
			total   int64
			partial bool
			err     error
		)
		for round := 1; round <= batches; round++ {
			var raw json.RawMessage
			raw, err = cloud.Catalog(appCode, target, round, batch)
			if err != nil {
				break
			}
			var cat Catalog
			cat, err = ParseCatalog(raw)
			if err != nil {
				break
			}
			all = append(all, cat.Releases...)
			total = cat.Total
			if len(cat.Releases) == 0 || int64(len(all)) >= cat.Total {
				break
			}
			if round == batches {
				partial = true
			}
			// Each batch goes up as it arrives. The wait is several round trips and
			// the first hundred releases are enough to start reading, so a page that
			// held them until the last round would be spending the whole of it showing
			// a shorter answer than it already has.
			sw.set(func() {
				sw.releases, sw.total = all, total
				// What is on screen is short of the stream while the rounds are still
				// turning, and the page says so once the reading is over - see the
				// notice this feeds.
				sw.partial = partial || int64(len(all)) < total
			})
		}
		// The file goes in before the page settles, so the read's last act is the post
		// that clears its spinner: a host whose window closes the moment the stream
		// lands cannot leave a goroutine still writing into its data folder, and
		// whoever waited for that post knows the memory is already on disk. It is kept
		// for a shelf with no application picked, under whichever platform the read
		// actually ran on - the file says whose stream it holds, which is what lets a
		// window that opens narrowed to this machine open onto an answer. See cache.go.
		if err == nil && !partial && appCode == "" {
			sw.remember(at, target, apps, site, all, total)
		}
		sw.set(func() {
			sw.loading = false
			if withApps && len(apps) > 0 {
				sw.apps, sw.siteTotal = apps, site
			}
			if err != nil {
				sw.err = err.Error()
				// Batches that did land stay on the page, but they are not the stream:
				// short of it is exactly what they are, and saying so is what keeps a
				// person from reading the first two pages as everything there is.
				if len(all) > 0 {
					sw.releases, sw.total, sw.partial = all, total, true
					sw.readAt = at
				}
				return
			}
			sw.releases, sw.total, sw.partial = all, total, partial
			sw.readAt = at
		})
	}()
}

// Loading says a read is in flight. The page draws this itself, so a host rarely
// needs it - but a window that wants to grey out its own refresh press, or a test
// that has to know the stream landed before it looks at the frame, can ask instead
// of guessing from a signal it cannot see.
func (sw *Shelf) Loading() bool { return sw.loading }

// Releases is the stream on screen, as the service last answered it. Hosts read it
// for the same reason they read Loading: to check what a round trip put there
// without reaching into fields that may be re-shaped between builds. The slice is
// the shelf's own - treat it as read-only.
func (sw *Shelf) Releases() []Release { return sw.releases }

// PickApp narrows the shelf to one application, which is what pressing a name in the
// left column does. The platform filter goes back to the shelf's own opening choice -
// this machine - rather than keeping whatever was selected: an application may not ship
// for the platform that was showing, and a page that answers with nothing while the
// filter reads a plausible word is the kind of empty that gets blamed on the network.
// Reload then widens that default to every platform when the picked application has
// nothing for this machine, so pressing a name never costs the shelf.
func (sw *Shelf) PickApp(name string) {
	if sw.app == name {
		return
	}
	sw.app = name
	sw.target, sw.targetIsDefault = LocalTarget(), true
	sw.Reload(false)
}

// PickTarget narrows the stream to one platform. The picker calls it after it has
// written the new value into sw.target. Pressing it is a choice, which is why the read
// stops treating the filter as the shelf's own default - see targetIsDefault.
func (sw *Shelf) PickTarget() {
	sw.targetIsDefault = false
	sw.Reload(false)
}

// ToggleNotes folds or opens one release's notes. The choice is kept by release id
// rather than by version string because a stream can carry the same version twice
// across a channel, and the id is what the row was drawn from. It is memory only:
// the shelf is a window someone opens to look, and a fold they left open last run
// is not a promise this run can keep about text it has not read yet.
func (sw *Shelf) ToggleNotes(id uint) {
	if sw.notes == nil {
		sw.notes = make(map[uint]bool)
	}
	sw.notes[id] = !sw.notes[id]
	sw.bump()
}

// notesOpen says whether one release's notes are unfolded.
func (sw *Shelf) notesOpen(id uint) bool { return sw.notes[id] }

// origin cuts a service address down to the "scheme://host" a package must have
// come from. An address that is not one is returned empty, which the shelf reads
// as "nowhere to take bytes from" and says in words.
func origin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// set runs a change on the main thread and rebuilds the page afterwards. Every
// write to the shelf's fields goes through it, so the view never sees a value
// half-updated by a goroutine.
func (sw *Shelf) set(fn func()) {
	sw.o.Post(func() { fn(); sw.bump() })
}

// bump pushes the rebuild signal. Setting it is what asks for a frame, so the
// shelf window redraws without the host having to walk its windows.
func (sw *Shelf) bump() { sw.rev.Set(sw.rev.Peek() + 1) }

// logf hands a line to the host's logger when it brought one. The shelf never
// shows these: an application list that failed costs the left column, and saying
// so in the page would read as a failure of the releases that did come through.
func (sw *Shelf) logf(format string, args ...any) {
	if sw.o.Logf != nil {
		sw.o.Logf(format, args...)
	}
}
