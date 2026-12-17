package software

import "fmt"

// Words are the shelf's strings. The library has no translator of its own, so
// every word has an English default here and the host overwrites the fields it
// has rendered — the same shape account's form Options use.
//
// A field carrying %s or %d is a format string, not a sentence: the shelf fills
// it in, so a translation keeps the placeholders the page needs to say a number
// or a path. Leaving one empty is asking for the English.
type Words struct {
	// WindowTitle names the shelf window; the host reads it for
	// shell.WindowOptions.Title, and the header's button tooltip for its label.
	WindowTitle string

	// The column headings and the two filter words.
	PlatformSoftware string
	AllApplications  string
	AllPlatforms     string
	ThisMachine      string
	ThisMachineAt    string // "This machine: %s"

	// What the page says while it has nothing to show, and why.
	Loading     string
	EmptyTitle  string
	EmptyFilter string
	EmptyNone   string

	// LastRead is when the shelf on screen was read, which the page says because a
	// remembered shelf opens instantly and an instant shelf looks a current one.
	// "%s" is a time within today and a date after it.
	LastRead string // "Last read %s"

	// The counts are the service's, so the page states them with its own words
	// around the service's numbers.
	PartialRead string // "Only the first %d releases were read; the service lists %d."
	InAll       string // "%d in all"
	DownloadsN  string // "%d downloads"
	DownloadsOf string // tooltip on one release's own count
	Built       string // tooltip on one release's build date

	// The notes fold: two presses, two words, so a screen reader hears what the
	// second one gives back.
	ShowNote     string
	CollapseNote string

	// Sign-in, said twice: once as a hint in the toolbar, once as the refusal a
	// guarded package meets before any bytes move.
	SignInHint  string
	NeedsSignIn string
	SignInFirst string

	// The two presses and where they leave the file.
	Download      string
	Install       string
	Refresh       string
	PackageFolder string
	ShowInFolder  string
	SavedTo       string // "Saved to %s"
	ProgressOf    string // "%s of %s"
	Started       string // the installer was handed to the system
	InstallHint   string // the command to type when the shelf could not start it
	NothingTaken  string // the folder does not exist yet
	NotTakeable   string // a row the page cannot offer a press for
	NotReady      string // the host has no session to ask of

	// The current release and this machine's platform, as badges.
	Current          string
	ThisMachineBadge string

	// The kinds, spelled out because the service's kinds are its own words and
	// a file name does not always say what the row is.
	KindInstaller string
	KindArchive   string
	KindDelta     string
	KindSums      string
	KindScript    string
	KindManifest  string
	KindFile      string
}

// withDefaults fills every word the host left out with the English the shelf
// was written against. Defaults live here rather than at each call site so a
// host that translates eleven of forty strings still gets a page that reads as
// one page.
func (w Words) withDefaults() Words {
	def(&w.WindowTitle, "Software Sharing")
	def(&w.PlatformSoftware, "Platform Software")
	def(&w.AllApplications, "All applications")
	def(&w.AllPlatforms, "All platforms")
	def(&w.ThisMachine, "This machine")
	def(&w.ThisMachineAt, "This machine: %s")
	def(&w.Loading, "Loading software…")
	def(&w.EmptyTitle, "No software to show")
	def(&w.EmptyFilter, "No release matches these filters. Pick another application or platform.")
	def(&w.EmptyNone, "The release service has nothing published yet. Refresh to ask again.")
	def(&w.LastRead, "Last read %s")
	def(&w.PartialRead, "Only the first %d releases were read; the service lists %d.")
	def(&w.InAll, "%d in all")
	def(&w.DownloadsN, "%d downloads")
	def(&w.DownloadsOf, "Downloads of this release")
	def(&w.Built, "Built")
	def(&w.ShowNote, "Show the whole note")
	def(&w.CollapseNote, "Collapse the note")
	def(&w.SignInHint, "Some packages need a sign-in")
	def(&w.NeedsSignIn, "Needs sign-in")
	def(&w.SignInFirst, "Sign in to take this package")
	def(&w.Download, "Download")
	def(&w.Install, "Install")
	def(&w.Refresh, "Refresh")
	def(&w.PackageFolder, "Package Folder")
	def(&w.ShowInFolder, "Show In Folder")
	def(&w.SavedTo, "Saved to %s")
	def(&w.ProgressOf, "%s of %s")
	def(&w.Started, "The installer was started")
	def(&w.InstallHint, "Could not start an installer. Run this in a terminal: %s")
	def(&w.NothingTaken, "No package has been taken yet")
	def(&w.NotTakeable, "This file cannot be taken from the shelf")
	def(&w.NotReady, "Release service not ready")
	def(&w.Current, "Current")
	def(&w.ThisMachineBadge, "This machine")
	def(&w.KindInstaller, "Installer")
	def(&w.KindArchive, "Archive")
	def(&w.KindDelta, "Delta")
	def(&w.KindSums, "Checksums")
	def(&w.KindScript, "Script")
	def(&w.KindManifest, "Manifest")
	def(&w.KindFile, "File")
	return w
}

// def leaves a word alone once a host has said it.
func def(target *string, fallback string) {
	if *target == "" {
		*target = fallback
	}
}

// say formats one of the shelf's parameterised words. It is a function so the
// call sites read as the sentence they build rather than as fmt.Sprintf with a
// field name inside it.
func say(format string, args ...any) string { return fmt.Sprintf(format, args...) }
