package software

// This file is where the shelf touches the machine: it lands a package in the
// host's package folder, checks the bytes against what the release promised, and
// either leaves the file there (Download) or hands it to the operating system
// (Install).
//
// Three rules hold this together, and they are the reason it is a file of its own
// rather than a few lines in the press handler:
//
//	bytes come from the release service and nowhere else;
//	a file is written to one flat folder this app owns, under a name it did not pick;
//	anything that did not arrive whole does not stay on disk.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Take lands one of a release's files on this machine, and hands it to the
// operating system as well when install is true.
//
// One package at a time: two downloads in flight would mean two half-written files
// in the same folder with the same names, a progress line that cannot say which of
// the two moved, and - worse - a ticket spent on a package that may never arrive.
// The press that comes while one is out is ignored rather than queued, because a
// person who pressed twice wants the file, not two promises.
func (sw *Shelf) Take(appCode string, art Artifact, install bool) {
	if sw.o.Cloud == nil {
		sw.set(func() { sw.err = sw.w.NotReady })
		return
	}
	if sw.busy != 0 {
		return
	}
	if art.ID == 0 || art.Name == "" {
		sw.set(func() { sw.err = sw.w.NotTakeable })
		return
	}
	// A package the service guards has no address until the ticket is bought with a
	// session, so the refusal is said before a download starts rather than as a
	// failure halfway through one.
	if art.URL == "" && !sw.o.Cloud.IsLoggedIn() {
		sw.set(func() { sw.err = sw.w.SignInFirst })
		return
	}
	sw.set(func() { sw.busy, sw.done, sw.size, sw.err, sw.msg = art.ID, 0, art.Size, "", "" })

	// The already-landed package is looked up here rather than in the goroutine: the
	// map of landed files belongs to the main thread, and reading it off a download's
	// own goroutine would be a second writer of the same map.
	held, ok := sw.Held(art.ID)
	if !ok {
		held = ""
	}

	cloud := sw.o.Cloud
	go func() {
		dst, err := sw.takePackage(cloud, appCode, art, held)
		if err != nil {
			sw.set(func() { sw.busy, sw.done = 0, 0; sw.err = err.Error() })
			return
		}
		sw.set(func() { sw.busy, sw.done = 0, 0; sw.rememberPackage(art.ID, dst) })
		if !install {
			sw.set(func() { sw.msg = say(sw.w.SavedTo, dst) })
			return
		}
		// The launch is outside a set on purpose: mygo forwards a shell call to the
		// main thread and waits for it, so asking from inside a closure already running
		// there would leave the program waiting on itself.
		if err := sw.o.Launch(dst); err != nil {
			sw.set(func() { sw.err = sw.launchWord(err) })
			return
		}
		sw.set(func() { sw.msg = sw.w.Started })
	}()
}

// launchWord is a failed hand-over as the page says it. An InstallError carries the command
// that would have installed the file, and the shelf's own words wrap it, because the
// sentence the desktop answers with - no application is registered for this file - tells a
// person what is missing rather than what to type.
func (sw *Shelf) launchWord(err error) string {
	var ie *InstallError
	if errors.As(err, &ie) {
		return say(sw.w.InstallHint, ie.Command)
	}
	return err.Error()
}

// takePackage returns the path of the artifact on this machine, fetching it if held
// is empty or no longer the bytes the release promised. It is a function of its own
// so the whole of where the bytes come from - the address the service gave, the
// ticket when it gave none, the folder, the checksum afterwards - reads in one
// place, and the caller only decides what to do with a package that arrived.
func (sw *Shelf) takePackage(cloud Cloud, appCode string, art Artifact, held string) (string, error) {
	// A package this run already landed is used again instead of fetched twice:
	// pressing Install after Download is asking for the second half of one job. The
	// digest is re-checked because anything on the machine may have edited, truncated
	// or deleted the file in the meantime, and a stale copy must not be installed.
	if held != "" && VerifySHA256(held, art.SHA256) == nil {
		return held, nil
	}
	from := art.URL
	if from == "" {
		u, err := cloud.Ticket(appCode, art.ID)
		if err != nil {
			return "", err
		}
		from = u
	}
	if err := sw.fromService(from); err != nil {
		return "", err
	}
	dir := sw.o.PackagesDir()
	// 0755 rather than a private 0700: the package manager reads this file as another
	// user (apt drops to _apt even for a path handed to it), and a folder nobody else may
	// enter makes that install print a warning about permissions for bytes that are
	// published on a download page anyway. The parent stays the host's data folder, which
	// is where the privacy was decided.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, SafeName(art.Name))
	// SafeName already took the file out of any folders its name carried. This is the
	// belt rather than a second opinion: the shelf writes one flat file into one flat
	// folder it owns, and a resolved path that has left that folder means a name this
	// app was never meant to write to disk under, whatever cleaned it on the way.
	if filepath.Dir(dst) != filepath.Clean(dir) {
		return "", errors.New("the release service named a file this app will not write")
	}

	// The progress line is the shelf's, so the throttle lives here rather than in the
	// fetch: Fetch says a chunk landed whenever one does, and the page decides how
	// often it can bear to hear about it. The last word always goes through, so a
	// finished download reads full rather than stuck short of it.
	var last time.Time
	err := Fetch(from, dst, func(done, total int64) {
		if total >= 0 && done < total && time.Since(last) < progressEvery {
			return
		}
		last = time.Now()
		sw.set(func() { sw.done, sw.size = done, total })
	})
	if err != nil {
		return "", err
	}
	if err := VerifySHA256(dst, art.SHA256); err != nil {
		// A package that does not match what the release promised is not a smaller
		// version of it, so the file goes rather than sitting in the folder looking
		// installable. Fetch already removed a partial write; this removes a whole one.
		_ = os.Remove(dst)
		return "", err
	}
	return dst, nil
}

// fromService is the rule the host's own updates keep: bytes are taken from the
// release service and nowhere else. A shelf that fetched wherever an artifact's row
// happened to name would be letting whoever wrote that row decide what gets run.
//
// Only the origin is compared - scheme and host - because the service hands out
// paths it chose, including the signed ones bought with a ticket.
func (sw *Shelf) fromService(rawURL string) error {
	want := origin(sw.o.Service)
	if want == "" {
		return errors.New("no release service address is set, so no package can be taken")
	}
	// Fetch refuses a scheme that is not http(s) later on; refusing it here as well
	// is what lets the message name the address instead of the transfer.
	got := origin(rawURL)
	if got == "" {
		return fmt.Errorf("%s is not an address a release service handed out", rawURL)
	}
	if !strings.EqualFold(got, want) {
		return fmt.Errorf("%s is not the release service, so its bytes are not taken", got)
	}
	return nil
}

// Held is what this run already landed for an artifact, and whether the file is
// still there. It is read on the main thread - the view asks for it to decide what a
// row looks like, and a press asks for it before handing the path down to the
// download - and written only inside a set, so no lock is needed.
func (sw *Shelf) Held(id uint) (string, bool) {
	path, ok := sw.files[id]
	if !ok || path == "" {
		return "", false
	}
	if st, err := os.Stat(path); err != nil || st.IsDir() {
		return "", false
	}
	return path, true
}

// rememberPackage notes a landed package for the rest of the run. It is kept in
// memory rather than settings on purpose: the shelf's promise is that pressing
// Install twice does not fetch twice, and a path remembered across runs would be a
// promise made about a file this app stopped being able to see.
func (sw *Shelf) rememberPackage(id uint, path string) {
	if sw.files == nil {
		sw.files = make(map[uint]string)
	}
	sw.files[id] = path
}

// OpenFolder points the file manager at the folder a package was written to, so an
// installer that was cancelled midway is found again without this app having to
// keep the file alive. A folder that was never created is said rather than opened:
// the operating system would answer with an error dialog about a path the person
// never chose.
func (sw *Shelf) OpenFolder() {
	dir := sw.o.PackagesDir()
	if _, err := os.Stat(dir); err != nil {
		sw.set(func() { sw.err = sw.w.NothingTaken })
		return
	}
	sw.o.Reveal(dir)
}

// Reveal shows one landed package where it sits.
func (sw *Shelf) Reveal(path string) {
	if path == "" {
		return
	}
	sw.o.Reveal(path)
}
