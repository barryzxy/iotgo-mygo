package software

import (
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// LocalTarget is this machine the way the release service names it, which is
// the form "windows-amd64" the update manifests already use. A shelf that
// listed every platform alike would offer an installer for another operating
// system; this is what the filter and the install button are compared against.
func LocalTarget() string { return runtime.GOOS + "-" + runtime.GOARCH }

// TargetsFor is the platform list one filter drop-down should hold: the
// targets of the applications being shown, in the order the service published
// them, without repeats. When an application is picked its own list wins, since
// that is the shorter one and it is the truth about what is on the shelf; when
// nothing is picked the union is what a person can filter by at all. An
// application with no target named is left out rather than offered as a blank,
// which a drop-down cannot show.
func TargetsFor(apps []App, appCode string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(one string) {
		if one == "" || seen[one] {
			return
		}
		seen[one] = true
		out = append(out, one)
	}
	for _, a := range apps {
		if appCode != "" && a.Name != appCode {
			continue
		}
		for _, t := range a.Targets {
			add(t)
		}
	}
	return out
}

// Installable answers whether this machine can be asked to run an artifact. Two
// things have to hold: the file is a package a manager takes — the service's kind, or
// an extension that is one — and its family is the family this machine installs from.
//
// The second half is what a release published for "linux-amd64" needs, because the
// target says Linux and nothing in the service says Debian or Red Hat while the same
// version ships a .deb and an .rpm under it. Promising an install for both hands an rpm
// to Ubuntu's software centre, which answers with an error page nobody can act on. When
// neither os-release nor the tools on disk name this machine's family the press is
// withheld rather than guessed: a row left with only its download button is a smaller
// claim than an install that cannot work.
func Installable(kind, name string) bool {
	return installableOn(runtime.GOOS, localPackageFamily(), kind, name)
}

// installableOn is the same judgement with the machine handed in, so it can be tested
// across every family instead of the one the machine running the suite happens to be.
// A file whose extension names no format falls back to the service's word, since a
// hand-published setup program with an unusual name is still what its publisher
// called it, and this shelf has no better evidence about it than the service has.
func installableOn(goos, family, kind, name string) bool {
	switch fam := packageFamily(name); fam {
	case "":
		return kind == KindInstaller
	case familyPort:
		return goos == "linux"
	default:
		return fam == family
	}
}

// SafeName is an artifact's name as a file this app is willing to write: the
// service's "name" column is already cleaned on the way in, but a name is only
// a name until something hands back one with a separator in it, and that is the
// difference between writing a package into the shelf's own folder and writing
// it somewhere else. Trailing dots and spaces go too, since Windows will not
// take them back.
func SafeName(name string) string {
	n := filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	n = strings.TrimSpace(n)
	if n == "" || n == "." || n == ".." || strings.ContainsAny(n, `<>:"|?*`) {
		return "package"
	}
	for strings.HasSuffix(n, ".") || strings.HasSuffix(n, " ") {
		n = n[:len(n)-1]
	}
	if n == "" {
		return "package"
	}
	return n
}

// ArtifactsFor returns the files of a release worth offering, in the order the
// page reads them: whatever can be installed first, then the archives, then the
// public companions (the checksum list and the install script). An artifact
// with neither a name nor an id is nothing the page can ask for, so it is
// dropped - the alternative is a row of buttons that cannot be pointed at.
func ArtifactsFor(rel Release) []Artifact {
	out := make([]Artifact, 0, len(rel.Artifacts))
	for _, a := range rel.Artifacts {
		if a.ID == 0 || a.Name == "" {
			continue
		}
		out = append(out, a)
	}
	// A small list sorted by insertion rather than sort.Slice: the kinds are
	// six, and the reader should see the order the service published them in.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && rank(out[j].Kind) < rank(out[j-1].Kind); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// rank is how far up a kind's row a shelf puts it. A kind this app has no name
// for sorts last rather than with the archives: whatever it turned out to be,
// it is not the package the person came for, and promising it the second seat
// would bury the archive under something unrecognised.
func rank(kind string) int {
	switch kind {
	case KindInstaller:
		return 0
	case KindArchive:
		return 1
	case KindDelta:
		return 2
	case KindSums:
		return 3
	case KindScript:
		return 4
	case KindManifest:
		return 5
	}
	return 6
}

// NotesOverflow says whether release notes need more room than the block the
// shelf folds them into. Two ways to run past it are counted, because notes
// arrive both ways: a wall of prose that wraps past the last line, and a list
// broken into more lines than the fold gives. The page asks so the control to
// open the notes is only offered when something was actually cut — a toggle for
// text that fits is a button that promises more than it can give.
//
// The line count is taken from the text with its trailing breaks dropped.
// Notes are published with a newline after the last line, and counting that as
// a line of its own would hand a three-line note in a three-line fold an
// overflow to open.
func NotesOverflow(notes string, lines, runes int) bool {
	if lines < 1 {
		lines = 1
	}
	trimmed := strings.TrimRight(notes, " \t\r\n")
	if trimmed == "" {
		return false
	}
	if strings.Count(trimmed, "\n")+1 > lines {
		return true
	}
	return len([]rune(trimmed)) > runes
}

// FormatBytes says a package's size the way a person reads one off a download
// page: three significant figures with the unit that keeps the number short.
// The service reports bytes, and 184549376 does not tell anybody anything.
func FormatBytes(n int64) string {
	if n < 0 {
		return "0 B"
	}
	const unit = 1024
	if n < unit {
		return strconv.FormatInt(n, 10) + " B"
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	value := float64(n) / float64(div)
	// One decimal only until it would print as a whole number anyway, so 1 MB
	// reads "1 MB" rather than "1.0 MB".
	if v := strconv.FormatFloat(value, 'f', 1, 64); strings.HasSuffix(v, ".0") {
		v = strings.TrimSuffix(v, ".0")
		return v + " " + byteUnits[exp]
	}
	return strconv.FormatFloat(value, 'f', 1, 64) + " " + byteUnits[exp]
}

var byteUnits = []string{"KB", "MB", "GB", "TB", "PB"}
