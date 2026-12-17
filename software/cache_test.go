package software

// The shelf's memory between runs: what a remembered answer may put on the page, and
// what a failed round trip must not take off it. None of this needs a window, and all
// of it is a claim the page makes about how fresh what it shows is - which is the part
// that can be wrong without anybody noticing.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// slowCloud is a release service that answers, refuses, or holds its answer until the test
// says so. Both reads can fail on their own because the shelf treats them separately: a
// failing application list costs the left column, not the page.
//
// at says a round trip for the stream has begun. It is sent before the answer, so everyone
// who receives it also sees everything the read had put on the page by then - which is the
// only honest moment to look at a page while the service still owes one.
type slowCloud struct {
	apps, catalog json.RawMessage
	appsErr       error
	catalogErr    error
	at, hold      chan struct{}
}

func (c *slowCloud) IsLoggedIn() bool { return true }

func (c *slowCloud) Apps() (json.RawMessage, error) {
	if c.appsErr != nil {
		return nil, c.appsErr
	}
	return c.apps, nil
}

func (c *slowCloud) Catalog(app, target string, page, pageSize int) (json.RawMessage, error) {
	if c.at != nil {
		// Buffered and dropped when full: a read that turns several pages must not be held
		// up by a test that already looked at the first one.
		select {
		case c.at <- struct{}{}:
		default:
		}
	}
	if c.hold != nil {
		<-c.hold
	}
	if c.catalogErr != nil {
		return nil, c.catalogErr
	}
	return c.catalog, nil
}

// Ticket never comes up here: remembering a shelf is about the two reads that fill it,
// and a download link expires by the minute, so no part of a ticket is kept.
func (c *slowCloud) Ticket(app string, id uint) (string, error) { return "", nil }

// newRememberingShelf stands a shelf whose memory lives in dir. The channel it returns
// carries one send per post, so a test reads the fields a write landed on the read's
// goroutine only after the edge that write established - and the count of them says
// which step of the read it is looking at.
func newRememberingShelf(t *testing.T, cloud Cloud, dir string) (*Shelf, chan struct{}) {
	t.Helper()
	posted := make(chan struct{}, 32)
	sw := New(Options{
		Cloud:       cloud,
		Service:     "https://u.test",
		PackagesDir: func() string { return t.TempDir() },
		CacheDir:    func() string { return dir },
		Post:        func(fn func()) { fn(); posted <- struct{}{} },
	})
	return sw, posted
}

// settled waits out n refreshes of the page, and fails instead of hanging when they do
// not come: a read that posts a different number of times than a test counted is a read
// that changed, not a slow machine. Waiting out the read's own last post is also how a
// test knows its goroutine is done with the folder it was handed - a memory written after
// it would be racing the temporary directory's cleanup.
func settled(t *testing.T, posted chan struct{}, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		select {
		case <-posted:
		case <-time.After(5 * time.Second):
			t.Fatalf("只等到 %d 次刷新，第 %d 次没来", i, i+1)
		}
	}
}

// held is a service the test parks part way through a read, which is how a test says "the
// remembered shelf went up before the answer did" about a page that cannot be changing: a
// read allowed to finish runs past the test and lands its answer over whatever was being
// looked at, and counting its refreshes is no help when the point of the test is that a
// wrong read would have made a different number of them.
//
// parked waits for the read to stand at the release stream; letGo lets it finish, which is
// the only way its goroutine stops writing into the folder the test was handed. letGo is
// once-guarded so a test that died before reaching it still frees the read.
type held struct {
	apps, catalog string
	at, hold      chan struct{}
	once          sync.Once
}

func newHeld(apps, catalog string) *held {
	return &held{apps: apps, catalog: catalog, at: make(chan struct{}, 4), hold: make(chan struct{})}
}

func (h *held) cloud() *slowCloud {
	return &slowCloud{apps: json.RawMessage(h.apps), catalog: json.RawMessage(h.catalog), at: h.at, hold: h.hold}
}

func (h *held) parked(t *testing.T) {
	t.Helper()
	select {
	case <-h.at:
	case <-time.After(5 * time.Second):
		t.Fatal("读取没有走到发布流那一步")
	}
}

func (h *held) letGo() { h.once.Do(func() { close(h.hold) }) }

// putCache writes the memory the way an earlier run left it, so a test can stand a
// remembered shelf without running the read that made it.
func putCache(t *testing.T, dir string, c shelfCache) {
	t.Helper()
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, cacheFile), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

// readCache is that file back, and the test's way to ask what this run left behind.
func readCache(t *testing.T, dir string) (shelfCache, bool) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, cacheFile))
	if err != nil {
		return shelfCache{}, false
	}
	var c shelfCache
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatalf("the shelf wrote something it cannot read back: %v", err)
	}
	return c, true
}

// twoReleases is a stream the service says it has in full, so a read that lands it is
// whole and a page that shows it has nothing to warn about. The cards carry the platform
// the test is running on because the window opens narrowed to it: a fixture naming
// another would have the read widen the filter halfway through, and the tests counting a
// read's posts would be counting a step that only happens on some machines.
var twoReleases = fmt.Sprintf(`{"items":[`+
	`{"id":1,"app":"a","target":"%s","version":"1.1","files":[{"id":11,"kind":"installer","name":"a-1.1.exe","size":10}]},`+
	`{"id":2,"app":"a","target":"%s","version":"1.0","files":[{"id":12,"kind":"installer","name":"a-1.0.exe","size":9}]}`+
	`],"total":2,"page":1,"pageSize":100}`, LocalTarget(), LocalTarget())

// oneApp is the application list that came back with it, shipping this machine.
var oneApp = fmt.Sprintf(`{"apps":[{"app":"a","targets":["%s"],"downloadTotal":7}],"downloadTotal":7}`, LocalTarget())

// noApps and noCatalog are a service answering cleanly that it has nothing. Tests that
// count a read's posts want one that lands rather than one that holds, since a remembered
// shelf must not be on the page even when the service has stopped hosting one.
const (
	noApps    = `{"apps":[],"downloadTotal":0}`
	noCatalog = `{"items":[],"total":0}`
)

// A window that opens onto a shelf while the stream is still being read is the whole
// point of remembering: nothing may be asked for before the page has something on it.
// The cached stream is also short of its total, which the page has to keep saying.
func TestReloadOpensWithTheRememberedShelf(t *testing.T) {
	dir := t.TempDir()
	when := time.Now().Add(-3 * time.Hour).Truncate(time.Second)
	putCache(t, dir, shelfCache{
		Service: "https://u.test", ReadAt: when, Target: LocalTarget(),
		Apps: []App{{Name: "a", Targets: []string{LocalTarget()}, DownloadTotal: 7}}, SiteTotal: 7,
		Releases: []Release{
			{ID: 9, App: "a", Target: LocalTarget(), Version: "0.9"},
			{ID: 8, App: "a", Target: LocalTarget(), Version: "0.8"},
		},
		Total: 5, Partial: true,
	})
	hold := newHeld(oneApp, twoReleases)
	defer hold.letGo()
	sw, posted := newRememberingShelf(t, hold.cloud(), dir)

	sw.Reload(true)
	// The stream is still held back at the service, so what the page holds here is what the
	// read put on it before the answer: the remembered shelf, and the application list.
	hold.parked(t)
	if len(sw.releases) != 2 {
		t.Fatalf("开窗后屏上是 %d 条发布，没把记住的那份先摆出来", len(sw.releases))
	}
	if !sw.loading {
		t.Error("读取还没回来，页却已经不转了")
	}
	if !sw.readAt.Equal(when) {
		t.Errorf("读取时间是 %v，应当还是写盘那次的 %v", sw.readAt, when)
	}
	if !sw.partial {
		t.Error("缓存里那份是截短的，页上却没当它是短的")
	}

	// Four refreshes in all: the loading mark, the remembered shelf, the applications, and
	// the answer. Waiting out the last of them is what tells this test the read is finished
	// writing - to the page, and to the file the next run reads.
	hold.letGo()
	settled(t, posted, 4)
	if sw.loading || sw.err != "" {
		t.Fatalf("读完还在 loading=%v，err=%q", sw.loading, sw.err)
	}
	if len(sw.releases) != 2 || sw.releases[0].Version != "1.1" || sw.partial {
		t.Errorf("服务答完之后屏上仍是 %v（partial=%v），没换成刚读到的那份", sw.releases, sw.partial)
	}
}

// The memory belongs to the service that filled it: an operator who moves the update
// address must not be shown the other server's software as what is on the shelf now.
func TestCacheFromAnotherServiceIsNotShown(t *testing.T) {
	dir := t.TempDir()
	putCache(t, dir, shelfCache{
		Service: "https://elsewhere.test", ReadAt: time.Now(),
		Releases: []Release{{ID: 9, App: "a", Version: "0.9"}}, Total: 1,
	})
	// The read is parked at the service, and the answer it eventually gives says the shelf
	// is empty: anything on screen while it stands there came out of the file.
	hold := newHeld(noApps, noCatalog)
	defer hold.letGo()
	sw, posted := newRememberingShelf(t, hold.cloud(), dir)
	sw.Reload(true)
	hold.parked(t)
	if len(sw.releases) != 0 {
		t.Errorf("另一座服务的货架摆上了屏：%v", sw.releases)
	}
	// The mark and the answer: two, because there was nothing to remember.
	hold.letGo()
	settled(t, posted, 2)
}

// A remembered stream says which shelf it holds, so a page narrowed to one application -
// which the memory never answers for - must not be filled from it.
func TestFiltersDoNotWearTheCachedStream(t *testing.T) {
	dir := t.TempDir()
	putCache(t, dir, shelfCache{
		Service: "https://u.test", ReadAt: time.Now(), Target: LocalTarget(),
		Releases: []Release{{ID: 9, App: "a", Target: LocalTarget(), Version: "0.9"}}, Total: 1,
	})
	hold := newHeld(noApps, noCatalog)
	defer hold.letGo()
	sw, posted := newRememberingShelf(t, hold.cloud(), dir)
	sw.app = "b"
	sw.Reload(true)
	hold.parked(t)
	if len(sw.releases) != 0 {
		t.Errorf("筛成了 b 却把全部那份摆出来：%v", sw.releases)
	}
	// And this narrower read must not be remembered as the shelf: the next window that
	// opens without a filter would then be shown one application's releases as all there is.
	hold.letGo()
	settled(t, posted, 2)
	if again, ok := readCache(t, dir); !ok || len(again.Releases) != 1 || again.Releases[0].ID != 9 {
		t.Errorf("带筛选的一趟改掉了记忆：%+v ok=%v", again, ok)
	}
}

// The window opens narrowed to this machine, so a stream remembered for another platform
// is not an answer for it: the page would open onto releases it cannot install and label
// them what the shelf has. The platform the file names is the only platform it speaks for.
func TestCacheForAnotherPlatformIsNotShown(t *testing.T) {
	dir := t.TempDir()
	putCache(t, dir, shelfCache{
		Service: "https://u.test", ReadAt: time.Now(), Target: "plan9-amd64",
		Releases: []Release{{ID: 9, App: "a", Target: "plan9-amd64", Version: "0.9"}}, Total: 1,
	})
	// The read is parked at the service, and the answer it eventually gives says the shelf
	// is empty: anything on screen while it stands there came out of the file.
	hold := newHeld(noApps, noCatalog)
	defer hold.letGo()
	sw, posted := newRememberingShelf(t, hold.cloud(), dir)
	sw.Reload(true)
	hold.parked(t)
	if len(sw.releases) != 0 {
		t.Errorf("别的平台记住的流摆上了屏：%v", sw.releases)
	}
	hold.letGo()
	settled(t, posted, 2)
}

// A file holding the whole shelf does answer a window narrowed to one platform, by keeping
// the cards that stand under it: the same releases the filter would have asked the service
// for, without the wait. That is arithmetic rather than a new promise, and only honest
// while the file is the whole stream - a cut one cannot say how many a platform has, so it
// says nothing about one.
func TestWholeShelfNarrowsToThePlatform(t *testing.T) {
	whole := shelfCache{
		Service: "https://u.test", ReadAt: time.Now(),
		Releases: []Release{
			{ID: 9, App: "a", Target: LocalTarget(), Version: "0.9"},
			{ID: 8, App: "a", Target: "plan9-amd64", Version: "0.8"},
		},
		Total: 2,
	}
	dir := t.TempDir()
	whole.ReadAt = whole.ReadAt.Truncate(time.Second)
	putCache(t, dir, whole)
	hold := newHeld(noApps, noCatalog)
	defer hold.letGo()
	sw, posted := newRememberingShelf(t, hold.cloud(), dir)
	sw.Reload(true)
	hold.parked(t)
	if len(sw.releases) != 1 || sw.releases[0].ID != 9 {
		t.Fatalf("整架的记忆没裁出本机那一条：%v", sw.releases)
	}
	// Counting the cards it kept is the whole of what the narrowed shelf claims, so the
	// figure comes off the arithmetic and the page stops saying the stream is short of
	// itself: it has everything there is under this filter.
	if sw.total != 1 || sw.partial {
		t.Errorf("裁剪后 total=%d、partial=%v，想要 1 与不是截短", sw.total, sw.partial)
	}
	if !sw.readAt.Equal(whole.ReadAt) {
		t.Errorf("读取时间是 %v，应当还是写盘那次的 %v", sw.readAt, whole.ReadAt)
	}
	// The mark, the remembered shelf, the answer.
	hold.letGo()
	settled(t, posted, 3)

	// The same cards cut short, which is the one shape of file that may not be narrowed.
	short := whole
	short.Total, short.Partial = 400, true
	dir2 := t.TempDir()
	putCache(t, dir2, short)
	other := newHeld(noApps, noCatalog)
	defer other.letGo()
	sw2, posted2 := newRememberingShelf(t, other.cloud(), dir2)
	sw2.Reload(true)
	other.parked(t)
	if len(sw2.releases) != 0 {
		t.Errorf("截短过的整架裁给了本机：%v", sw2.releases)
	}
	other.letGo()
	settled(t, posted2, 2)
}

// A read that came back broken is not what the memory is for: the file keeps the last
// whole answer, the column keeps the applications it was given, and the page says what
// failed instead of quietly emptying itself.
func TestAFailedReadKeepsTheLastWholeShelf(t *testing.T) {
	dir := t.TempDir()
	sw, posted := newRememberingShelf(t, &slowCloud{
		apps: json.RawMessage(oneApp), catalog: json.RawMessage(twoReleases),
	}, dir)
	sw.Reload(true)
	settled(t, posted, 3)
	got, ok := readCache(t, dir)
	if !ok || len(got.Releases) != 2 || got.Service != "https://u.test" {
		t.Fatalf("读完没留下可用的记忆：%+v ok=%v", got, ok)
	}

	// The next run meets a service that answers nothing at all.
	bad := errors.New("the release service is not answering")
	sw2, posted2 := newRememberingShelf(t, &slowCloud{appsErr: bad, catalogErr: bad}, dir)
	sw2.Reload(true)
	settled(t, posted2, 3)
	if len(sw2.releases) != 2 || len(sw2.apps) != 1 {
		t.Errorf("读失败把记住的货架冲掉了：发布 %d 条、软件 %d 个", len(sw2.releases), len(sw2.apps))
	}
	if sw2.err == "" {
		t.Error("读失败却没说清是读失败")
	}
	if again, _ := readCache(t, dir); len(again.Releases) != 2 {
		t.Errorf("这一趟把文件改成了 %d 条，上次那份完整的还在不在", len(again.Releases))
	}
}

// An answer with nothing in it is not worth a file: a service having a bad day looks
// the same as a service with nothing published, and the difference is only visible in
// what the next open finds.
func TestAnEmptyAnswerIsNotRemembered(t *testing.T) {
	dir := t.TempDir()
	sw, posted := newRememberingShelf(t, &slowCloud{
		apps:    json.RawMessage(noApps),
		catalog: json.RawMessage(noCatalog),
	}, dir)
	sw.Reload(true)
	settled(t, posted, 2)
	if _, ok := readCache(t, dir); ok {
		t.Error("什么都没读到的这一趟还是留下了一个文件")
	}
}

// manyReleases is a whole stream the service answers in one page, generated because the
// bound the memory keeps is a few hundred cards and nobody wants them typed out by hand.
func manyReleases(n int) json.RawMessage {
	var b strings.Builder
	b.WriteString(`{"items":[`)
	for i := 1; i <= n; i++ {
		if i > 1 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":%d,"app":"a","target":%q,"version":"1.0.%d"}`, i, LocalTarget(), i)
	}
	fmt.Fprintf(&b, `],"total":%d,"page":1,"pageSize":100}`, n)
	return json.RawMessage(b.String())
}

// The memory is bounded and says so. Past the bound it keeps the releases a person can read
// down and marks itself short: rewriting the whole of a stream's notes on every open is a
// slow price for its tail, and a truncated memory that does not know it is a page of
// missing releases presented as everything there is.
func TestABigShelfIsRememberedShort(t *testing.T) {
	dir := t.TempDir()
	sw, posted := newRememberingShelf(t, &slowCloud{
		apps:    json.RawMessage(oneApp),
		catalog: manyReleases(cacheReleases + 40),
	}, dir)
	sw.Reload(true)
	settled(t, posted, 3)
	got, ok := readCache(t, dir)
	if !ok {
		t.Fatal("读完一整架却没留下记忆")
	}
	if len(got.Releases) != cacheReleases {
		t.Errorf("文件里留了 %d 条，上限是 %d", len(got.Releases), cacheReleases)
	}
	if !got.Partial || got.Total != int64(cacheReleases+40) {
		t.Errorf("截短了却写着 partial=%v、total=%d", got.Partial, got.Total)
	}
}

// How old the shelf is has to be readable in the space of a toolbar line: the minute it
// was read today, the day it was read before that, and nothing at all when the page has
// never been anywhere.
func TestStampSaysTodayOrThatDate(t *testing.T) {
	now := time.Date(2026, 12, 14, 9, 30, 0, 0, time.Local)
	for _, tc := range []struct {
		name string
		at   time.Time
		want string
	}{
		{"同一天的早些时候", now.Add(-2 * time.Hour), "07:30"},
		{"昨天", now.AddDate(0, 0, -1), "2026-12-13"},
		{"去年", now.AddDate(-1, 0, 0), "2025-12-14"},
		{"还没读过", time.Time{}, ""},
	} {
		if got := stamp(now, tc.at); got != tc.want {
			t.Errorf("%s: stamp = %q, want %q", tc.name, got, tc.want)
		}
	}
}
