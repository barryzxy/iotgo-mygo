package software

// The shelf's own judgements, tested without a window: which platform the filter
// offers, which download figure the head quotes, which reason the empty page gives,
// and what the two presses refuse before any byte moves. None of this needs a
// desktop, and all of it is a sentence on the page that can be wrong.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
)

// testCloud is a release service that answers with what the test put in it. The
// reads are only recorded so a test can say which round trip a press cost.
type testCloud struct {
	apps      json.RawMessage
	logged    bool
	ticket    string
	ticketErr error
	bought    []uint
}

func (c *testCloud) IsLoggedIn() bool { return c.logged }

func (c *testCloud) Apps() (json.RawMessage, error) { return c.apps, nil }

// Catalog answers with nothing: a test that wants the stream reads it through
// ParseCatalog itself, and one that wants the filters never gets here.
func (c *testCloud) Catalog(app, target string, page, pageSize int) (json.RawMessage, error) {
	return json.RawMessage(`{"items":[],"total":0}`), nil
}

func (c *testCloud) Ticket(app string, id uint) (string, error) {
	c.bought = append(c.bought, id)
	return c.ticket, c.ticketErr
}

// newTestShelf builds a shelf whose posts run where they were posted from, so a
// test can read the state a press left behind without a frame loop.
func newTestShelf(cloud Cloud, service string, dir func() string) *Shelf {
	return New(Options{
		Cloud:       cloud,
		Service:     service,
		PackagesDir: dir,
		Post:        func(fn func()) { fn() },
	})
}

// gateCloud answers only once the test lets it, and says from the goroutine that ran
// the read when a post landed. Without it a test that pressed something would be
// reading fields the read is still writing.
type gateCloud struct {
	testCloud
	gate   chan struct{}
	posted chan struct{}
}

func (c *gateCloud) Catalog(app, target string, page, pageSize int) (json.RawMessage, error) {
	<-c.gate
	return c.testCloud.Catalog(app, target, page, pageSize)
}

// The platform filter is what a person narrows a stream with, so it may only offer
// what the shelf holds - and it must never drop the choice already made, because the
// picker is handed a value it expects to find in its own list.
func TestTargetsHoldWhatCanBeFiltered(t *testing.T) {
	sw := New(Options{Post: func(fn func()) { fn() }, PackagesDir: func() string { return t.TempDir() }})
	sw.apps = []App{
		{Name: "a", Targets: []string{"windows-amd64", "linux-amd64"}},
		{Name: "b", Targets: []string{"windows-amd64", "darwin-arm64"}},
	}
	sw.target = allFilter
	if got := sw.targets(); len(got) != 4 || got[0] != allFilter {
		t.Errorf("all applications = %v, want the union behind a no-filter choice", got)
	}
	sw.app = "b"
	if got := sw.targets(); len(got) != 3 || got[2] != "darwin-arm64" {
		t.Errorf("application b = %v", got)
	}
	// A service that stopped shipping the platform still on the filter must not
	// silently widen the stream back to everything.
	sw.target = "plan9-amd64"
	if got := sw.targets(); !contains(got, "plan9-amd64") {
		t.Errorf("targets = %v, want the current choice kept in the list", got)
	}
}

// The download figure has to be about what is on screen, which means it moves when
// either filter moves, and says nothing at all about an application the service
// never reported.
func TestDownloadsQuotesTheRightFigure(t *testing.T) {
	sw := New(Options{Post: func(fn func()) { fn() }, PackagesDir: func() string { return t.TempDir() }})
	sw.apps = []App{{
		Name: "a", DownloadTotal: 120,
		TargetTotals: map[string]int64{"windows-amd64": 100},
	}}
	sw.siteTotal = 1590
	sw.app, sw.target = allFilter, allFilter
	if got := sw.downloads(); got != 1590 {
		t.Errorf("nothing filtered = %d, want the site total", got)
	}
	sw.app = "a"
	if got := sw.downloads(); got != 120 {
		t.Errorf("application a = %d, want its own total", got)
	}
	sw.target = "windows-amd64"
	if got := sw.downloads(); got != 100 {
		t.Errorf("with a platform = %d, want that pair's total", got)
	}
	// A platform the application reports no figure for falls back to the
	// application's own rather than to zero: the releases under it are still the
	// application's.
	sw.target = "darwin-arm64"
	if got := sw.downloads(); got != 120 {
		t.Errorf("unreported platform = %d, want the application total", got)
	}
	sw.app = "gone"
	if got := sw.downloads(); got != 0 {
		t.Errorf("an application the list does not carry = %d, want nothing claimed", got)
	}
}

// Two empties that look alike are not the same thing: one is the service's answer,
// the other is this page's filter, and only the second can name what to loosen.
func TestEmptyWordsBlameTheRightSide(t *testing.T) {
	sw := New(Options{Post: func(fn func()) { fn() }, PackagesDir: func() string { return t.TempDir() }})
	sw.app, sw.target = allFilter, allFilter
	if got := sw.emptyWords(); got != sw.w.EmptyNone {
		t.Errorf("unfiltered = %q", got)
	}
	sw.app = "a"
	if got := sw.emptyWords(); got != sw.w.EmptyFilter {
		t.Errorf("filtered by application = %q", got)
	}
	// The platform a window opens on is one of these filters: nobody picked it, but the
	// page is still holding back every other platform, so an empty there has to name the
	// filter rather than blame a service that answered exactly what was asked.
	sw2 := New(Options{Post: func(fn func()) { fn() }, PackagesDir: func() string { return t.TempDir() }})
	if sw2.target != LocalTarget() {
		t.Fatalf("opening platform = %q, want this machine", sw2.target)
	}
	if got := sw2.emptyWords(); got != sw2.w.EmptyFilter {
		t.Errorf("filtered by platform = %q", got)
	}
}

// Picking the name that is already picked must not spend a round trip, and picking
// another must put the platform back to this machine: an application may not ship for
// the platform that was showing, and a page that answers with nothing while the filter
// reads a plausible word gets blamed on the network. Reload then widens that opening
// choice to the whole stream when the application has nothing for this machine, so
// pressing a name never costs the shelf.
func TestPickAppMovesTheFiltersTogether(t *testing.T) {
	cloud := &gateCloud{gate: make(chan struct{}), posted: make(chan struct{}, 4)}
	sw := New(Options{
		Cloud:       cloud,
		Service:     "https://u.test",
		PackagesDir: func() string { return t.TempDir() },
		Post:        func(fn func()) { fn(); cloud.posted <- struct{}{} },
	})
	sw.app, sw.target = allFilter, "linux-amd64"
	sw.PickApp(allFilter)
	select {
	case <-cloud.posted:
		t.Error("re-picking the same choice went back to the service")
	default:
	}
	if sw.target != "linux-amd64" {
		t.Errorf("re-picking the same choice reset the platform to %q", sw.target)
	}

	sw.PickApp("a")
	// The filters are settled before the read goes out, so they can be read here;
	// the two posts are the loading mark and the answer landing.
	if sw.app != "a" || sw.target != LocalTarget() {
		t.Errorf("filters = %q, %q, want the new application with this machine's platform", sw.app, sw.target)
	}
	if !sw.targetIsDefault {
		t.Error("picking an application left the platform reading as somebody's own choice")
	}
	<-cloud.posted
	close(cloud.gate)
	<-cloud.posted
	if sw.loading {
		t.Error("the page still reads loading after the stream came back")
	}
}

// noted is a release service that keeps the platform each stream read was asked about.
// Which platform a window opens on is a claim about the question it puts to the service,
// so a test has to see the question and not only the answer.
type noted struct {
	testCloud
	targets []string
}

func (c *noted) Catalog(app, target string, page, pageSize int) (json.RawMessage, error) {
	c.targets = append(c.targets, target)
	return c.testCloud.Catalog(app, target, page, pageSize)
}

// newNotedShelf stands a shelf talking to one of those and returns the channel its posts
// come down. No CacheDir: these tests are about the question the read asked, so nothing
// may answer it out of a file.
func newNotedShelf(t *testing.T, cloud *noted) (*Shelf, chan struct{}) {
	t.Helper()
	posted := make(chan struct{}, 16)
	sw := New(Options{
		Cloud:       cloud,
		Service:     "https://u.test",
		PackagesDir: func() string { return t.TempDir() },
		Post:        func(fn func()) { fn(); posted <- struct{}{} },
	})
	return sw, posted
}

// appsPublishing is an application list naming the platforms the service ships, which is
// what the opening platform is checked against.
func appsPublishing(targets ...string) json.RawMessage {
	list := make([]string, len(targets))
	for i, one := range targets {
		list[i] = fmt.Sprintf("%q", one)
	}
	return json.RawMessage(fmt.Sprintf(`{"apps":[{"app":"a","targets":[%s]}],"downloadTotal":0}`,
		strings.Join(list, ",")))
}

// The window opens narrowed to the platform it runs on: the shelf's first question is
// about the software this machine can install, not a list of names the operator has to
// rule out one by one before they can see anything.
func TestShelfOpensOnItsOwnPlatform(t *testing.T) {
	cloud := &noted{}
	cloud.apps = appsPublishing(LocalTarget(), "plan9-amd64")
	sw, posted := newNotedShelf(t, cloud)
	if sw.target != LocalTarget() || !sw.targetIsDefault {
		t.Fatalf("opening platform = %q, default=%v, want this machine, nobody's choice", sw.target, sw.targetIsDefault)
	}

	sw.Reload(true)
	// Three posts - the mark, the applications, the answer - because the platform it opened
	// on is one the service ships, so the read had no reason to widen it.
	settled(t, posted, 3)
	if len(cloud.targets) != 1 || cloud.targets[0] != LocalTarget() {
		t.Errorf("the stream was read for %v, want this machine alone", cloud.targets)
	}
	if sw.target != LocalTarget() {
		t.Errorf("the read moved the opening platform to %q", sw.target)
	}
}

// An opening choice is not a promise. A machine the service publishes nothing for would
// open onto an empty page and be blamed on the network, so the default gives way to the
// whole shelf - but a platform somebody picked by hand is not taken off them by a read
// they did not ask to be widened, and an empty answer to their question is the answer.
func TestOnlyTheOpeningPlatformGivesWay(t *testing.T) {
	cloud := &noted{}
	cloud.apps = appsPublishing("plan9-amd64")
	sw, posted := newNotedShelf(t, cloud)

	sw.Reload(true)
	// Four rather than three: widening the filter costs the page one more redraw before the
	// answer lands, and that is the post a test counting them must not lose.
	settled(t, posted, 4)
	// The widening is decided off the application list the same read just brought back, so it
	// happens before the first round is asked for: one read, for the whole stream, rather than
	// a round trip for a platform this read already knows the service has nothing on. %q and
	// not %v because a filter that went empty prints as nothing at all.
	if len(cloud.targets) != 1 || cloud.targets[0] != "" {
		t.Errorf("the stream was read for %q, want the whole shelf asked for once", cloud.targets)
	}
	if sw.target != allFilter || sw.targetIsDefault {
		t.Errorf("after widening = %q, default=%v, want the no-filter choice read as settled", sw.target, sw.targetIsDefault)
	}

	// The same service, the same platform, one difference: this time somebody asked for it.
	hand := &noted{}
	hand.apps = appsPublishing("plan9-amd64")
	sw2, posted2 := newNotedShelf(t, hand)
	sw2.target, sw2.targetIsDefault = LocalTarget(), false
	sw2.Reload(true)
	settled(t, posted2, 3)
	if len(hand.targets) != 1 || hand.targets[0] != LocalTarget() {
		t.Errorf("a platform picked by hand was read as %v", hand.targets)
	}
	if sw2.target != LocalTarget() {
		t.Errorf("the page took the choice away: %q", sw2.target)
	}
}

// Without a session there is nothing to buy a guarded package with, and the shelf
// says so at the press rather than starting a transfer that must fail.
func TestTakeRefusesBeforeItStarts(t *testing.T) {
	cloud := &testCloud{}
	sw := newTestShelf(cloud, "https://u.test", func() string { return t.TempDir() })
	sw.Take("a", Artifact{ID: 3, Name: "setup.exe", Kind: KindInstaller}, false)
	if sw.err != sw.w.SignInFirst {
		t.Errorf("a guarded package with no session = %q, want the sign-in refusal", sw.err)
	}
	if len(cloud.bought) != 0 {
		t.Errorf("a ticket was bought for a package that was refused: %v", cloud.bought)
	}
	// A row the page cannot ask the service about is refused in the same place, and
	// a shelf with no service at all says it is not ready instead of panicking.
	sw.err = ""
	sw.Take("a", Artifact{Name: "no-id.exe"}, false)
	if sw.err != sw.w.NotTakeable {
		t.Errorf("an artifact without an id = %q", sw.err)
	}
	bare := newTestShelf(nil, "", func() string { return t.TempDir() })
	bare.Take("a", Artifact{ID: 3, Name: "setup.exe"}, false)
	if bare.err != bare.w.NotReady {
		t.Errorf("no cloud at all = %q, want the readiness said in words", bare.err)
	}
	// One package at a time: a press while one is in flight changes nothing, and a
	// ticket is not spent on it.
	busy := newTestShelf(&testCloud{}, "https://u.test", func() string { return t.TempDir() })
	busy.busy = 9
	busy.Take("a", Artifact{ID: 3, URL: "https://u.test/setup.exe", Name: "setup.exe"}, true)
	if busy.err != "" || busy.busy != 9 {
		t.Errorf("a press during a download = %q, busy %d", busy.err, busy.busy)
	}
}

// A shelf built before the host has anything to read answers in words: the window
// was opened on purpose, and a panic in it would take the application down.
func TestReloadWithoutACloudSaysSo(t *testing.T) {
	sw := newTestShelf(nil, "", func() string { return t.TempDir() })
	sw.Reload(true)
	if sw.err != sw.w.NotReady {
		t.Errorf("reload with no cloud = %q", sw.err)
	}
	if sw.loading {
		t.Error("a read that never started is marked as running")
	}
}

// The page has to keep drawing on the second frame and on the one after an answer
// landed, because that is when the shelf's own state gets read back: it keeps a
// scroll place per column, and a place that was only built for the first pass
// shows up as a crash once a download starts posting. That is exactly what a
// ScrollState taken as a zero value did - its reactive signals are nil until
// NewScrollState makes them - and no single-frame test could see it.
func TestPageKeepsDrawingAcrossFrames(t *testing.T) {
	draw := func(releases []Release) {
		sw := newTestShelf(&testCloud{}, "https://u.test", func() string { return t.TempDir() })
		sw.apps = []App{{Name: "iotgo-serial", Targets: []string{LocalTarget()}}}
		sw.app, sw.target = "iotgo-serial", LocalTarget()
		sw.releases = releases
		tt := uitest.Open(t, sw.Page, 900, 620)
		tt.Frame()
		tt.Frame()
		// One card becoming two goes through the same door an answer lands by: the
		// folded notes and the space between rows are re-laid out, not rebuilt from
		// scratch.
		sw.set(func() { sw.releases = append(sw.releases, releaseWithFile(5, "1.5.0")) })
		tt.Frame()
	}
	draw([]Release{releaseWithFile(4, "1.4.0")})
	draw(nil)
}

// releaseWithFile is the shortest release the page can be asked to lay out: a
// version with one installer under it, which is what every branch of the detail
// pane is written around.
func releaseWithFile(id uint, version string) Release {
	return Release{
		ID: id, App: "iotgo-serial", Target: LocalTarget(), Version: version, IsCurrent: true,
		Notes: "a line the operator may want to read",
		Artifacts: []Artifact{{ID: id*10 + 1, Kind: KindInstaller, Name: "setup.exe",
			Size: 1024, URL: "https://u.test/setup.exe"}},
	}
}

// The words an empty Options leaves alone still have to be English, or the page
// shows a hole where a button label should be.
func TestWordsFallBackToEnglish(t *testing.T) {
	sw := New(Options{Post: func(fn func()) { fn() }, PackagesDir: func() string { return t.TempDir() }})
	for name, got := range map[string]string{
		"WindowTitle": sw.w.WindowTitle,
		"Download":    sw.w.Download,
		"Install":     sw.w.Install,
		"NotReady":    sw.w.NotReady,
		"KindFile":    sw.w.KindFile,
	} {
		if got == "" {
			t.Errorf("Words.%s fell back to nothing", name)
		}
	}
	// A host that translated one word keeps it: the defaults are a floor, not a
	// replacement for the host's own strings.
	host := Words{Download: "获取"}
	if got := host.withDefaults().Download; got != "获取" {
		t.Errorf("a host's word was overwritten with %q", got)
	}
}

// Switching language is a host event the shelf window cannot see for itself, so it
// hands a new set in. What must survive the swap is everything the operator was
// doing - the picked filters, the applications already read, the package landed on
// disk - and what must change is only the words: a page that keeps the previous
// language's strings is a page that never got switched.
func TestSetWordsReSaysThePageWithoutLosingIt(t *testing.T) {
	dir := t.TempDir()
	// Held reads the disk, so the remembered package has to be a file that is really
	// there: a path to nothing reads back as "not landed yet".
	landed := filepath.Join(dir, "a-setup.exe")
	if err := os.WriteFile(landed, []byte("bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	sw := New(Options{
		Post:        func(fn func()) { fn() },
		PackagesDir: func() string { return dir },
		Words:       Words{Download: "取", NotReady: "没接上"},
	})
	sw.apps = []App{{Name: "a", Targets: []string{LocalTarget()}}}
	sw.app, sw.target = "a", LocalTarget()
	sw.files = map[uint]string{7: landed}

	before := sw.rev.Peek()
	sw.SetWords(Words{Download: "下载"})

	if sw.rev.Peek() != before+1 {
		t.Error("new words did not ask the page to be made anew")
	}
	if sw.w.Download != "下载" {
		t.Errorf("Download = %q, want the word just handed in", sw.w.Download)
	}
	// A word the second set leaves out goes back to English rather than staying in
	// the language before it: the shelf cannot know which language that was.
	if sw.w.NotReady != "Release service not ready" {
		t.Errorf("NotReady = %q, want the English it falls back to", sw.w.NotReady)
	}
	if sw.app != "a" || sw.target != LocalTarget() || len(sw.apps) != 1 {
		t.Errorf("the swap moved the filters or dropped the list: %q/%q/%d", sw.app, sw.target, len(sw.apps))
	}
	if held, ok := sw.Held(7); !ok || held != landed {
		t.Errorf("Held(7) = %q (%v), want the package this run landed", held, ok)
	}
}
