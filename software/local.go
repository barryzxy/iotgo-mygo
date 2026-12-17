package software

// This file answers the question the release service does not ask: which package
// format *this* machine takes. The service groups its files by target platform, and
// one "linux-amd64" release is published with both a .deb and an .rpm — the target
// names the kernel and nothing names the package manager. Handing the wrong family to
// the desktop's software centre is what this is here to prevent: it fails with a page
// that says nothing a person can act on.
//
// The reading is done once and kept. The shelf draws a row per artifact and rebuilds
// the page whenever a filter moves, so a window that asked the disk what machine it
// was on for every row would read one file dozens of times to reach one answer.

import (
	"os"
	"runtime"
	"strings"
	"sync"
)

// The families are the package manager's word rather than the file's, because one
// manager takes several extensions: .exe, .msi and .msp are all Windows.
const (
	familyDeb = "deb"
	familyRpm = "rpm"
	familyWin = "win"
	familyMac = "mac"
	familyApk = "apk"
	// familyPort is an AppImage: it carries its own dependencies and is run rather
	// than installed, so no manager is involved and any Linux takes it.
	familyPort = "appimage"
)

// osReleasePath is where Linux says who it is. The judgements made over its contents are
// tested through readLocalFamily and familyFromOSRelease, which take their input as an
// argument — this is the one place that says where the real machine keeps it.
var osReleasePath = "/etc/os-release"

// localPackageFamily is this machine's family, empty when the shelf cannot name it.
// A Linux whose os-release this code cannot place may still say what it takes by
// having the tool installed: reading that beats guessing from a distribution name
// nobody has heard of, and it is the only way such a machine gets an Install button at
// all. Only a deb-family machine has dpkg, so the answer cannot point a Fedora at apt.
var localPackageFamily = sync.OnceValue(func() string {
	if f := readLocalFamily(runtime.GOOS, osReleasePath); f != "" {
		return f
	}
	if runtime.GOOS == "linux" {
		return familyFromPaths(dpkgPaths)
	}
	return ""
})

// dpkgPaths are where the Debian tool sits on the systems that have it. /bin is a
// symlink to /usr/bin on every current Debian-family release, but an old install or a
// stripped container answers on only one of the two.
var dpkgPaths = []string{"/usr/bin/dpkg", "/bin/dpkg"}

// familyFromPaths places a machine by the package tools it has on disk, and answers
// empty when it has none. The list comes from the caller so that a test decides over
// files it made itself rather than over whatever the machine it runs on has installed.
func familyFromPaths(paths []string) string {
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return familyDeb
		}
	}
	return ""
}

// readLocalFamily takes the family per operating system: the three named ones report
// their own without asking the disk, and a Linux can only be read out of
// /etc/os-release — a file it cannot read leaves the family unknown rather than
// guessed. Both the OS and the path come from the caller so that every branch can be
// reached from a test running on any of them.
func readLocalFamily(goos, path string) string {
	switch goos {
	case "windows":
		return familyWin
	case "darwin":
		return familyMac
	case "android":
		return familyApk
	case "linux":
		raw, err := os.ReadFile(path)
		if err != nil {
			return ""
		}
		return familyFromOSRelease(string(raw))
	}
	return ""
}

// familyFromOSRelease reads ID and ID_LIKE out of /etc/os-release and answers with the
// family they name.
//
// ID is weighed before ID_LIKE because a derivative writes its own name there and its
// ancestor in ID_LIKE, and the machine's present self is the one to believe: a distro
// that changed families in its history has the old one in ID_LIKE.
//
// An id this list does not know stays unknown rather than being guessed at, because a
// wrong guess is the failure being fixed here and an unknown costs one button.
func familyFromOSRelease(content string) string {
	var own, like []string
	for _, line := range strings.Split(content, "\n") {
		key, val, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		// The value is quoted and may end in a carriage return, both of which come off
		// before the split: ID_LIKE carries more than one name, separated by spaces.
		toks := strings.Fields(strings.Trim(strings.TrimSpace(val), `"'`))
		switch strings.TrimSpace(key) {
		case "ID":
			own = append(own, toks...)
		case "ID_LIKE":
			like = append(like, toks...)
		}
	}
	// Two passes rather than one concatenation: append(own, like...) would write
	// through own's backing array, and nothing here needs that to be someone else's bug.
	for _, list := range [][]string{own, like} {
		for _, id := range list {
			if f := familyOfID(strings.ToLower(id)); f != "" {
				return f
			}
		}
	}
	return ""
}

// familyIDs names the distros this shelf can place, keyed by the lower-case id that
// /etc/os-release reports. A name spelled with a capital here can never be reached —
// the lookup runs on a lower-cased id — so the list is data rather than a switch, and
// placeIDsAreLowercase keeps that from being discovered on a user's machine.
//
// An id missing from the table is unknown, which costs one button rather than the error
// page a wrong entry would give; that is why this holds the names a desktop is likely to
// meet and not every spin-off. Arch and its derivatives stay out on purpose: pacman
// installs a package built on the machine from a PKGBUILD, which is not something a
// release on this shelf is, so knowing the family would still leave nothing to hand over.
var familyIDs = map[string]string{
	"ubuntu": familyDeb, "debian": familyDeb, "linuxmint": familyDeb, "lmde": familyDeb,
	"deepin": familyDeb, "uos": familyDeb, "raspbian": familyDeb, "elementary": familyDeb,
	"pop": familyDeb, "zorin": familyDeb, "neon": familyDeb, "kdeneon": familyDeb,
	"tuxedo": familyDeb, "trisquel": familyDeb, "peppermint": familyDeb, "mx": familyDeb,
	"bunsenlabs": familyDeb, "sparky": familyDeb, "antix": familyDeb, "devuan": familyDeb,
	"kali": familyDeb, "parrot": familyDeb, "pureos": familyDeb,

	"fedora": familyRpm, "rhel": familyRpm, "centos": familyRpm, "rocky": familyRpm,
	"almalinux": familyRpm, "oraclelinux": familyRpm, "clearos": familyRpm,
	"cloudlinux": familyRpm, "scientific": familyRpm, "suse": familyRpm, "opensuse": familyRpm,
	"opensuse-leap": familyRpm, "opensuse-tumbleweed": familyRpm, "sles": familyRpm,
	"sled": familyRpm, "mageia": familyRpm, "openmandriva": familyRpm, "rosa": familyRpm,
	"altlinux": familyRpm, "tencentos": familyRpm, "alinux": familyRpm,

	"alpine": familyApk, "postmarketos": familyApk,
}

// familyOfID matches a lower-cased distro name to the family it installs from.
func familyOfID(id string) string { return familyIDs[id] }

// packageFamily names the family an artifact's file belongs to, or "" when it is not a
// package any of these managers takes — an archive, a script, a checksum list. The
// extension is the only evidence here, because the service's kind says "installer" for
// the .deb and the .rpm alike, and telling those apart is the whole point.
func packageFamily(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".deb"):
		return familyDeb
	case strings.HasSuffix(lower, ".rpm"):
		return familyRpm
	case strings.HasSuffix(lower, ".exe"), strings.HasSuffix(lower, ".msi"), strings.HasSuffix(lower, ".msp"):
		return familyWin
	case strings.HasSuffix(lower, ".pkg"), strings.HasSuffix(lower, ".dmg"):
		return familyMac
	case strings.HasSuffix(lower, ".apk"):
		return familyApk
	case strings.HasSuffix(lower, ".appimage"):
		return familyPort
	}
	return ""
}

// formatLabel is the word the badge adds: the format spelled the way the file's own
// name spells it, so the row is telling something a person can check against the
// download rather than a term the shelf invented. A file whose family this shelf has
// no name for has no format to say either.
func formatLabel(name string) string {
	if packageFamily(name) == "" {
		return ""
	}
	i := strings.LastIndexByte(name, '.')
	if i < 0 || i == len(name)-1 {
		return ""
	}
	return strings.ToLower(name[i+1:])
}
