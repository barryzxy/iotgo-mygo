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

// What the install button promises is a package this machine can run, so the judgement
// is checked per machine rather than per extension: one Linux release carries a .deb and
// an .rpm, and the row that cannot be installed here must not offer to. The machine is
// handed in so the suite says the same thing wherever it runs.
func TestInstallableOnEachMachine(t *testing.T) {
	for _, c := range []struct {
		goos, family, kind, name string
		want                     bool
	}{
		// The pair that started this: the same version, two families, one machine.
		{"linux", familyDeb, KindInstaller, "iotgo-mqttbroker_0.6.5_amd64.deb", true},
		{"linux", familyDeb, KindInstaller, "iotgo-mqttbroker-0.6.5-1.x86_64.rpm", false},
		{"linux", familyRpm, KindInstaller, "iotgo-mqttbroker_0.6.5_amd64.deb", false},
		{"linux", familyRpm, KindInstaller, "iotgo-mqttbroker-0.6.5-1.x86_64.rpm", true},
		// A machine the shelf cannot place gets neither: an absent button is a smaller
		// claim than a download that cannot be installed.
		{"linux", "", KindInstaller, "app_1.0_amd64.deb", false},
		// A package is only offered where its own operating system is running.
		{"windows", familyWin, KindInstaller, "setup.exe", true},
		{"windows", familyWin, KindArchive, "iotgo-serial-1.0-windows-amd64.msi", true},
		{"windows", familyWin, KindInstaller, "app_1.0_amd64.deb", false},
		{"darwin", familyMac, KindInstaller, "app-1.0.pkg", true},
		{"darwin", familyMac, KindInstaller, "setup.exe", false},
		// An AppImage is run rather than installed, so any Linux takes it and nothing
		// else does.
		{"linux", familyDeb, KindInstaller, "app-1.0-x86_64.AppImage", true},
		{"linux", "", KindInstaller, "app-1.0-x86_64.AppImage", true},
		{"windows", familyWin, KindInstaller, "app-1.0-x86_64.AppImage", false},
		// An unusual name leaves the service the last word, since it is the only one
		// that knows what the file is.
		{"linux", familyDeb, KindInstaller, "installer", true},
		{"linux", familyDeb, KindArchive, "installer", false},
		// And the kinds nobody should press install for stay that way.
		{"linux", familyDeb, KindScript, "install.sh", false},
		{"linux", familyDeb, KindArchive, "app-linux-amd64.tar.gz", false},
		{"linux", familyDeb, KindDelta, "1.0-to-1.1-linux-amd64.delta", false},
		{"linux", familyDeb, KindSums, "SHA256SUMS", false},
		{"windows", familyWin, KindArchive, "app-windows-amd64.zip", false},
	} {
		if got := installableOn(c.goos, c.family, c.kind, c.name); got != c.want {
			t.Errorf("installableOn(%s, %s, %s, %s) = %v, want %v",
				c.goos, c.family, c.kind, c.name, got, c.want)
		}
	}
}

// The shelf learns its machine from /etc/os-release, so the reading is checked against
// text rather than against whatever the test host has installed: a derivative names
// itself in ID and its ancestor in ID_LIKE, and the two great families arrive with both.
func TestFamilyFromOSRelease(t *testing.T) {
	for _, c := range []struct{ name, content, want string }{
		{"ubuntu", "NAME=\"Ubuntu\"\nID=ubuntu\n", familyDeb},
		{"mint names itself, ubuntu is the ancestor", "ID=linuxmint\nID_LIKE=\"ubuntu debian\"\n", familyDeb},
		{"an ancestor alone still names the family", "ID=somebrandnew\nID_LIKE=\"debian\"\n", familyDeb},
		{"fedora", "ID=fedora\nVERSION_ID=41\n", familyRpm},
		{"suse writes its ancestors in order", "ID=opensuse-leap\nID_LIKE=\"suse fedora\"\n", familyRpm},
		{"alpine", "ID=alpine\n", familyApk},
		{"arch builds its packages locally, so there is nothing to hand over", "ID=arch\n", ""},
		// A distro with no name on the list is still placed by an ancestor that does —
		// which is what ID_LIKE is for.
		{"an unnamed distro is placed by its ancestor", "ID=kylin\nID_LIKE=\"rhel centos fedora\"\n", familyRpm},
		{"an unknown id with no ancestor", "ID=somethingsmall\n", ""},
		{"quotes, carriage returns and a stray space", "ID = \"ubuntu\"\r\n", familyDeb},
		{"no ids at all", "NAME=\"Nothing\"\nPRETTY_NAME=\"Nothing 1.0\"\n", ""},
		{"empty", "", ""},
	} {
		if got := familyFromOSRelease(c.content); got != c.want {
			t.Errorf("%s: familyFromOSRelease = %q, want %q", c.name, got, c.want)
		}
	}
}

// A name in the table is matched against a lower-cased id, so one written with a capital
// sits there doing nothing: the shelf would call the machine unknown and hide a button it
// means to show. Listing a name against no family is the same silence in another spelling.
func TestPlacedIDsReachWhatTheyClaim(t *testing.T) {
	for id, family := range familyIDs {
		if id != strings.ToLower(id) {
			t.Errorf("familyIDs has %q, which no lower-cased id can reach", id)
		}
		if family == "" {
			t.Errorf("familyIDs maps %q to no family; leave an unknown one out instead", id)
		}
	}
}

// The file is what a release is read from on Linux, so a machine whose os-release is
// missing or unreadable reports an unknown family instead of failing the page — and the
// systems that name themselves need no file at all, which is why they answer even when
// the path points at nothing.
func TestReadLocalFamilyTakesWhatItCan(t *testing.T) {
	for _, goos := range []string{"windows", "darwin", "android"} {
		if readLocalFamily(goos, filepath.Join(t.TempDir(), "absent")) == "" {
			t.Errorf("%s read an os-release file it should not need", goos)
		}
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "os-release")
	if got := readLocalFamily("linux", path); got != "" {
		t.Errorf("a Linux with no os-release = %q, want unknown", got)
	}
	if err := os.WriteFile(path, []byte("ID=ubuntu\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := readLocalFamily("linux", path); got != familyDeb {
		t.Errorf("ubuntu = %q, want %q", got, familyDeb)
	}
}

// A Linux that cannot name its distribution names it by what it installed, and one with
// neither answer stays unknown instead of being placed by a guess.
func TestFamilyFromPathsTakesTheToolThatExists(t *testing.T) {
	there := filepath.Join(t.TempDir(), "dpkg")
	if err := os.WriteFile(there, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(t.TempDir(), "dpkg")
	if got := familyFromPaths([]string{gone, there}); got != familyDeb {
		t.Errorf("dpkg on disk = %q, want %q", got, familyDeb)
	}
	if got := familyFromPaths([]string{gone}); got != "" {
		t.Errorf("nothing on disk = %q, want unknown", got)
	}
}

// Two installer rows under one release have to be told apart by the badge alone, since
// the service names both kinds the same way and that is where a person decides which one
// to press.
func TestKindWordSeparatesTwoInstallers(t *testing.T) {
	sw := newTestShelf(&testCloud{}, "https://u.test", func() string { return t.TempDir() })
	deb, rpm := sw.kindWord(KindInstaller, "app_0.6.5_amd64.deb"), sw.kindWord(KindInstaller, "app-0.6.5-1.x86_64.rpm")
	if deb == rpm {
		t.Errorf("two installer rows share the badge %q", deb)
	}
	if !strings.HasSuffix(deb, "deb") || !strings.HasSuffix(rpm, "rpm") {
		t.Errorf("badges = %q, %q, want each to end with its own format", deb, rpm)
	}
	// A kind with no format to name says only what the service said.
	if got := sw.kindWord(KindArchive, "app-linux-amd64.tar.gz"); got != sw.w.KindArchive {
		t.Errorf("an archive's badge = %q, want the kind's word alone", got)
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
