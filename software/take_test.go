package software

// Where the bytes come from and where they land. These are the three rules the
// shelf makes about the machine: a package is fetched only from the release
// service, it is written only inside the folder the host named, and it is kept only
// while it still matches the digest the release published.

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// serving is a release service that hands out one file and counts the times it was
// asked, so a test can tell a reused package from a fetched one.
type serving struct {
	body     []byte
	requests int
}

func (s *serving) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.requests++
	_, _ = w.Write(s.body)
}

// TestTakeFromServiceOnly says a package is not fetched from wherever its row
// happened to name: whoever wrote that row would otherwise be deciding what gets
// run here.
func TestTakeFromServiceOnly(t *testing.T) {
	srv := &serving{body: []byte("the setup program")}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	dir := t.TempDir()
	art := Artifact{ID: 3, Name: "setup.exe", Kind: KindInstaller}

	// The catalogued address is another host's: the bytes are refused before anything
	// is written.
	bought := &testCloud{ticket: ts.URL + "/setup.exe"}
	sw := newTestShelf(bought, "https://u.test", func() string { return dir })
	_, err := sw.takePackage(bought, "a", art, "")
	if err == nil {
		t.Fatal("bytes were taken from a host the shelf was not pointed at")
	}
	if !strings.Contains(err.Error(), "not the release service") {
		t.Errorf("the refusal does not name the service: %v", err)
	}
	// A row with no address has to buy a ticket to be fetched at all, so the ticket is
	// spent - but no byte moves, because the address it bought is not the service's.
	if srv.requests != 0 {
		t.Errorf("the other host was fetched %d times", srv.requests)
	}
	if len(bought.bought) != 1 {
		t.Errorf("tickets = %v, want the one address the shelf had to ask for", bought.bought)
	}
	// The same ticket from the service the shelf was pointed at is taken.
	allowedHost := newTestShelf(&testCloud{ticket: ts.URL + "/setup.exe"}, ts.URL, func() string { return dir })
	if _, err := allowedHost.takePackage(&testCloud{ticket: ts.URL + "/setup.exe"}, "a", art, ""); err != nil {
		t.Errorf("a ticket from the release service itself was refused: %v", err)
	}

	// With the service pointing where the bytes actually are, the same package lands.
	allowed := newTestShelf(&testCloud{}, ts.URL, func() string { return dir })
	art.URL = ts.URL + "/setup.exe"
	dst, err := allowed.takePackage(&testCloud{}, "a", art, "")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(dst); string(got) != string(srv.body) {
		t.Errorf("wrote %q", got)
	}
}

// A name from the service is only ever a file name: it must not take this app out of
// the folder it keeps its downloads in, whatever the picker said it was called.
func TestTakeWritesOneFileInTheFolder(t *testing.T) {
	srv := &serving{body: []byte("payload")}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	dir := filepath.Join(t.TempDir(), "packages")
	sw := newTestShelf(&testCloud{}, ts.URL, func() string { return dir })

	dst, err := sw.takePackage(&testCloud{}, "a", Artifact{
		ID: 8, URL: ts.URL + "/evil", Name: `..\..\escape.exe`, Kind: KindInstaller,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(dst) != filepath.Clean(dir) || filepath.Base(dst) != "escape.exe" {
		t.Errorf("landed at %q, want escape.exe inside the package folder", dst)
	}
	// The folder is made on the way, because a shelf that was never opened has no
	// reason to have created it earlier.
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		t.Errorf("the package folder was not made: %v", err)
	}
}

// The digest is the only thing between a person and running whatever came down the
// line, so a package that does not match it goes back off the disk rather than
// staying in the folder looking installable.
func TestTakeDropsADigestMismatch(t *testing.T) {
	body := []byte("the setup program")
	srv := &serving{body: body}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	dir := t.TempDir()
	sw := newTestShelf(&testCloud{}, ts.URL, func() string { return dir })
	art := Artifact{ID: 9, URL: ts.URL + "/setup.exe", Name: "setup.exe",
		SHA256: strings.Repeat("0", 64), Kind: KindInstaller}

	dst, err := sw.takePackage(&testCloud{}, "a", art, "")
	if err == nil {
		t.Fatal("a package that failed its checksum was accepted")
	}
	if _, statErr := os.Stat(dst); statErr == nil {
		t.Error("the refused package was left on disk")
	}
	// The right digest passes, and the file stays for the press that follows.
	sum := sha256.Sum256(body)
	art.SHA256 = hex.EncodeToString(sum[:])
	dst, err = sw.takePackage(&testCloud{}, "a", art, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, statErr := os.Stat(dst); statErr != nil {
		t.Errorf("the accepted package was not kept: %v", statErr)
	}
}

// Pressing Install after Download is the second half of one job, so the file already
// on disk is used again - but only while it is still the bytes the release promised.
func TestTakeReusesAHeldPackage(t *testing.T) {
	srv := &serving{body: []byte("payload")}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	dir := t.TempDir()
	held := filepath.Join(dir, "setup.exe")
	if err := os.WriteFile(held, srv.body, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(srv.body)
	sw := newTestShelf(&testCloud{}, ts.URL, func() string { return dir })
	art := Artifact{ID: 11, URL: ts.URL + "/setup.exe", Name: "setup.exe",
		SHA256: hex.EncodeToString(sum[:])}

	dst, err := sw.takePackage(&testCloud{}, "a", art, held)
	if err != nil {
		t.Fatal(err)
	}
	if dst != held || srv.requests != 0 {
		t.Errorf("landed at %q after %d requests, want the copy already here", dst, srv.requests)
	}
	// Something on the machine edited the file: the stale copy must not be installed,
	// so it is fetched again instead of handed back.
	if err := os.WriteFile(held, []byte("tampered with"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := sw.takePackage(&testCloud{}, "a", art, held); err != nil {
		t.Fatal(err)
	}
	if srv.requests != 1 {
		t.Errorf("requests = %d, want the tampered copy replaced by a fetch", srv.requests)
	}
}

// Landed files are what a row says it already has: remembered by id, and only while
// the file is actually still there.
func TestHeldPackageFollowsTheFile(t *testing.T) {
	sw := newTestShelf(&testCloud{}, "https://u.test", func() string { return t.TempDir() })
	if _, ok := sw.Held(4); ok {
		t.Error("a package never taken is reported as landed")
	}
	path := filepath.Join(t.TempDir(), "setup.exe")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	sw.rememberPackage(4, path)
	if got, ok := sw.Held(4); !ok || got != path {
		t.Errorf("held = %q, %v", got, ok)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, ok := sw.Held(4); ok {
		t.Error("a deleted package is still reported as landed")
	}
}

// The folder button points the file manager at a folder that exists. Asked before
// anything was taken, it says so in the page instead of letting the operating system
// answer with an error dialog about a path nobody chose.
func TestOpenFolderSaysWhenThereIsNothingToOpen(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "packages")
	sw := newTestShelf(&testCloud{}, "https://u.test", func() string { return missing })
	sw.OpenFolder()
	if sw.err != sw.w.NothingTaken {
		t.Errorf("an absent folder = %q, want it said in words", sw.err)
	}
}
