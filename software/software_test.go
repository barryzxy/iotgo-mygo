package software

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The shelf is built out of the release service's field names, and a name it no
// longer matches reads as an empty page rather than as a mistake: an application
// whose "app" arrived under another key is an application nobody can pick.
func TestParseReadsTheServicesShapes(t *testing.T) {
	apps, site, err := ParseApps([]byte(`{"apps":[{
		"app":"iotgo-serial","isDefault":true,"gated":true,
		"targets":["windows-amd64","linux-amd64"],
		"downloadTotal":120,
		"targetTotals":[{"target":"windows-amd64","downloadTotal":100},{"target":"linux-amd64","downloadTotal":20}]
	},{"app":"","downloadTotal":9}],"downloadTotal":1590}`))
	if err != nil {
		t.Fatal(err)
	}
	if site != 1590 {
		t.Errorf("site total = %d", site)
	}
	if len(apps) != 1 {
		t.Fatalf("apps = %d, want the unnamed one dropped", len(apps))
	}
	got := apps[0]
	if got.Name != "iotgo-serial" || !got.IsDefault || !got.Gated || got.DownloadTotal != 120 {
		t.Errorf("app = %+v", got)
	}
	if len(got.Targets) != 2 || got.TargetTotals["linux-amd64"] != 20 {
		t.Errorf("targets = %v, totals = %v", got.Targets, got.TargetTotals)
	}

	cat, err := ParseCatalog([]byte(`{"items":[{
		"id":7,"app":"iotgo-serial","target":"windows-amd64","version":"1.4.0",
		"notes":"first","channel":"stable","builtAt":"2026-03-15T12:00:00Z","isCurrent":true,
		"downloadCount":5,
		"files":[{"id":0,"kind":"installer","name":"ghost.exe"},
			{"id":31,"kind":"archive","name":"a.tar.gz","size":2048,"sha256":"ABCD","url":"https://u/x"},
			{"id":32,"kind":"installer","name":"setup.exe","size":4096,"sha256":"beef"}]
	}],"total":41,"page":2,"pageSize":20}`))
	if err != nil {
		t.Fatal(err)
	}
	if cat.Total != 41 || cat.Page != 2 || cat.PageSize != 20 {
		t.Errorf("paging = %+v", cat)
	}
	if len(cat.Releases) != 1 {
		t.Fatalf("releases = %d", len(cat.Releases))
	}
	rel := cat.Releases[0]
	if !rel.IsCurrent || rel.DownloadCount != 5 || len(rel.Artifacts) != 3 {
		t.Errorf("release = %+v", rel)
	}
	// The digest is compared case-insensitively later, so it is lowered once here
	// rather than at every place a file is checked.
	if rel.Artifacts[1].SHA256 != "abcd" {
		t.Errorf("sha256 = %q", rel.Artifacts[1].SHA256)
	}
	// An artifact the service guards comes back with no address at all; the shelf
	// reads that as "ask for a ticket", so it must survive the parse as empty.
	if rel.Artifacts[2].URL != "" {
		t.Errorf("gated artifact url = %q", rel.Artifacts[2].URL)
	}
	if when, ok := rel.BuiltTime(); !ok || when.Year() != 2026 {
		t.Errorf("builtAt = %q read as %v, %v", rel.BuiltAt, when, ok)
	}
}

// A body that is not the service's JSON is said in words, because an empty shelf
// and a service behind a broken proxy look the same otherwise.
func TestParseRefusesGarbage(t *testing.T) {
	if _, _, err := ParseApps([]byte(`<html>502</html>`)); err == nil {
		t.Error("ParseApps took HTML as an answer")
	}
	if _, err := ParseCatalog([]byte(`"items"`)); err == nil {
		t.Error("ParseCatalog took a bare string as an answer")
	}
	// No answer at all is an empty shelf, not a failure: a first visit with
	// nothing published must be able to say so in its own words.
	if cat, err := ParseCatalog(nil); err != nil || len(cat.Releases) != 0 {
		t.Errorf("empty body = %+v, %v", cat, err)
	}
}

// The row of files under a release is the shelf's whole promise, so its order and
// its refusals are both checked: what can be installed leads, and an entry the
// page could not ask for by id is not offered at all.
func TestArtifactsForOrdersAndRefuses(t *testing.T) {
	rel := Release{Artifacts: []Artifact{
		{ID: 9, Kind: KindSums, Name: "SHA256SUMS"},
		{ID: 5, Kind: KindInstaller, Name: "setup.exe"},
		{ID: 0, Kind: KindInstaller, Name: "no-id.exe"},
		{ID: 7, Kind: "mystery", Name: "mystery.bin"},
		{ID: 6, Kind: KindArchive, Name: "a.tar.gz"},
	}}
	got := ArtifactsFor(rel)
	if len(got) != 4 {
		t.Fatalf("artifacts = %+v, want the one without an id dropped", got)
	}
	want := []string{KindInstaller, KindArchive, KindSums, "mystery"}
	for i, kind := range want {
		if got[i].Kind != kind {
			t.Errorf("position %d = %s, want %s", i, got[i].Kind, kind)
		}
	}
}

// What the platform filter offers is what the shelf actually holds, so a target is
// named once even when three applications ship for it, and picking an application
// narrows the list to that one's own platforms.
func TestTargetsForUnionsAndNarrows(t *testing.T) {
	apps := []App{
		{Name: "a", Targets: []string{"windows-amd64", "linux-amd64", ""}},
		{Name: "b", Targets: []string{"windows-amd64", "darwin-arm64"}},
	}
	if got := TargetsFor(apps, ""); len(got) != 3 || got[0] != "windows-amd64" || got[2] != "darwin-arm64" {
		t.Errorf("all applications = %v, want the three platforms without repeats", got)
	}
	if got := TargetsFor(apps, "b"); len(got) != 2 || got[1] != "darwin-arm64" {
		t.Errorf("application b = %v", got)
	}
	if got := TargetsFor(nil, ""); got != nil {
		t.Errorf("an empty shelf = %v, want nothing to filter by", got)
	}
}

// What the install button promises is a package the operating system can run, so
// both halves of that judgement are the service's, not a guess at an extension.
func TestInstallable(t *testing.T) {
	for _, c := range []struct {
		kind, name string
		want       bool
	}{
		{KindInstaller, "setup.exe", true},
		{KindArchive, "iotgo-serial-1.0-windows-amd64.msi", true},
		{KindArchive, "iotgo-serial-1.0-windows-amd64.zip", false},
		{KindScript, "install.ps1", false},
		{KindDelta, "1.0-to-1.1-windows-amd64.delta", false},
		{KindSums, "SHA256SUMS", false},
		{"", "no-extension", false},
	} {
		if got := Installable(c.kind, c.name); got != c.want {
			t.Errorf("Installable(%q, %q) = %v", c.kind, c.name, got)
		}
	}
}

// A name from the service is only ever a file name: written as one, it must not
// carry this app out of the folder it keeps its downloads in.
func TestSafeNameStaysOneFile(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"setup.exe", "setup.exe"},
		{"..\\..\\windows\\system32\\evil.exe", "evil.exe"},
		{"../../etc/passwd", "passwd"},
		{"sub/dir/pkg.tar.gz", "pkg.tar.gz"},
		{"", "package"},
		{".", "package"},
		{"..", "package"},
		{"bad:name.exe", "package"},
		{"trailing. ", "trailing"},
	} {
		if got := SafeName(c.in); got != c.want {
			t.Errorf("SafeName(%q) = %q, want %q", c.in, got, c.want)
		}
		if strings.ContainsAny(SafeName(c.in), `/\`) {
			t.Errorf("SafeName(%q) still has a separator", c.in)
		}
	}
}

// Sizes are read off a download page, where 184549376 says nothing.
func TestFormatBytes(t *testing.T) {
	for _, c := range []struct {
		n    int64
		want string
	}{{0, "0 B"}, {999, "999 B"}, {1024, "1 KB"}, {1536, "1.5 KB"},
		{20 * 1024 * 1024, "20 MB"}, {184549376, "176 MB"}, {-5, "0 B"}} {
		if got := FormatBytes(c.n); got != c.want {
			t.Errorf("FormatBytes(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

// The digest the release published is the only thing standing between a person
// and running whatever came down the line, so a mismatch has to be refused - and
// a release that published no digest must not be refused for it.
func TestVerifySHA256(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pkg.bin")
	body := []byte("the whole package")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	if err := VerifySHA256(path, strings.ToUpper(hex.EncodeToString(sum[:]))); err != nil {
		t.Errorf("the right digest was refused: %v", err)
	}
	if err := VerifySHA256(path, "0000000000000000000000000000000000000000000000000000000000000000"); err == nil {
		t.Error("a wrong digest was accepted")
	}
	if err := VerifySHA256(path, ""); err != nil {
		t.Errorf("an absent digest was treated as a failure: %v", err)
	}
	if err := VerifySHA256(filepath.Join(dir, "gone.bin"), "ab"); err == nil {
		t.Error("a missing file was accepted")
	}
}

// A download lands whole or not at all, and says how far it got on the way.
func TestFetchWritesTheWholeFile(t *testing.T) {
	body := []byte(strings.Repeat("x", 600<<10))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The length is declared, because a body that arrives chunked gives the
		// client nothing to show a percentage against, and the shelf's progress
		// line is written for the case where there is a total to divide by.
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	dst := filepath.Join(dir, "setup.exe")
	var seen [][2]int64
	if err := Fetch(srv.URL+"/setup.exe", dst, func(done, total int64) {
		seen = append(seen, [2]int64{done, total})
	}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(body) {
		t.Fatalf("wrote %d of %d bytes", len(got), len(body))
	}
	// Progress is said in chunks rather than per read, and the last word is the
	// whole file: a bar that never moves while the bytes come down is the same as
	// no bar at all, and one that stops short of the end is a bar that lied.
	if len(seen) < 2 {
		t.Fatalf("progress = %v, want a move part-way and the whole at the end", seen)
	}
	if seen[len(seen)-1][0] != int64(len(body)) {
		t.Errorf("last progress = %v", seen[len(seen)-1])
	}
	if seen[0][0] <= 0 || seen[0][0] >= int64(len(body)) {
		t.Errorf("first progress = %v", seen[0])
	}
	for _, s := range seen {
		if s[1] != int64(len(body)) {
			t.Errorf("progress %v carried an unknown total", s)
		}
	}
}

// A refused download leaves nothing behind to be mistaken for a package.
func TestFetchLeavesNoPartialFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "the ticket expired", http.StatusForbidden)
	}))
	defer srv.Close()

	dst := filepath.Join(t.TempDir(), "setup.exe")
	err := Fetch(srv.URL+"/setup.exe?dt=x", dst, nil)
	if err == nil {
		t.Fatal("a 403 was taken as a download")
	}
	if !strings.Contains(err.Error(), "expired") {
		t.Errorf("the service's reason was dropped: %v", err)
	}
	if _, statErr := os.Stat(dst); statErr == nil {
		t.Error("the refused download left a file behind")
	}
}

// The address a package is fetched from comes off the network, and a scheme that
// reads the disk is not a download.
func TestFetchRefusesNonHTTP(t *testing.T) {
	path := filepath.Join(t.TempDir(), "elsewhere.bin")
	if err := Fetch("file://"+path, filepath.Join(t.TempDir(), "x.bin"), nil); err == nil {
		t.Error("a file: address was fetched")
	}
}

// The fold has to know when it cut something, because the page only offers the press that
// opens the notes when there is more to see. Notes come both ways - a long line that wraps
// and a list broken by hand - and a published note usually ends with a newline that is not
// a line of text.
func TestNotesOverflow(t *testing.T) {
	for _, one := range []struct {
		notes string
		want  bool
	}{
		{"", false},
		{"   \n\n  ", false},
		{"One line.", false},
		{"a\nb\nc", false},
		{"a\nb\nc\n", false},
		{"a\nb\nc\n\n", false},
		{"a\nb\nc\nd", true},
		{strings.Repeat("x", 151), true},
		{strings.Repeat("x", 150), false},
	} {
		if got := NotesOverflow(one.notes, 3, 150); got != one.want {
			t.Errorf("NotesOverflow(%q, 3, 150) = %v, want %v", one.notes, got, one.want)
		}
	}
}
