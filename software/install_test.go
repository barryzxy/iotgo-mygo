package software

// Which program installs a landed package, and what the shelf says when it cannot name
// one. The judgment worth testing is the one a machine can defeat: the shelf must pick a
// manager that is really on this box, must not start one that cannot become root, and must
// not treat a family it has no manager for as if it had one.

import (
	"errors"
	"strings"
	"testing"
)

// hasProgs stands a machine in front of the caller: lookup answers found for the names in
// have and an error for everything else, so a test can be a Debian with apt, a container
// with only dpkg, or a desktop with no elevation helper at all.
func hasProgs(have ...string) func(string) (string, error) {
	set := map[string]bool{}
	for _, h := range have {
		set[h] = true
	}
	return func(prog string) (string, error) {
		if set[prog] {
			return "/usr/bin/" + prog, nil
		}
		return "", errors.New("not on this machine")
	}
}

// TestInstallArgvPicksWhatIsInstalled says the front end wins over the low-level tool when
// a machine has both, and that the low-level tool is still used when it is all there is -
// a container has dpkg but no apt.
func TestInstallArgvPicksWhatIsInstalled(t *testing.T) {
	if got := strings.Join(installArgv("linux", familyDeb, "/tmp/a.deb", hasProgs("apt", "dpkg", "pkexec"), false, false), " "); got != "pkexec apt -o APT::Sandbox::User=root install --yes /tmp/a.deb" {
		t.Errorf("argv = %q, want apt rather than dpkg when both are on the machine", got)
	}
	if got := strings.Join(installArgv("linux", familyDeb, "/tmp/a.deb", hasProgs("dpkg", "sudo"), false, true), " "); got != "sudo dpkg -i /tmp/a.deb" {
		t.Errorf("argv = %q, want dpkg to be used when the machine has no front end", got)
	}
	// An rpm machine must not be handed an apt line, and the other way round.
	if got := strings.Join(installArgv("linux", familyRpm, "/tmp/a.rpm", hasProgs("apt", "dnf", "pkexec"), false, false), " "); got != "pkexec dnf install --assumeyes /tmp/a.rpm" {
		t.Errorf("argv = %q, want the rpm family answered with an rpm manager", got)
	}
	if got := strings.Join(installArgv("linux", familyDeb, "/tmp/a.deb", hasProgs("dnf", "pkexec"), false, true), " "); got != "" {
		t.Errorf("argv = %q, want nothing to run when the machine has no manager for the family", got)
	}
}

// TestInstallArgvNeedsAWayToBecomeRoot: a manager started as an unprivileged user only prints
// a refusal, so a process that cannot ask for root gets no command line and the shelf says
// what to type instead. sudo counts only when there is a terminal for it to prompt on, and a
// process that is already root is not wrapped in anything.
func TestInstallArgvNeedsAWayToBecomeRoot(t *testing.T) {
	if got := installArgv("linux", familyDeb, "/tmp/a.deb", hasProgs("apt"), false, false); got != nil {
		t.Errorf("argv = %v, want none when the machine cannot become root", got)
	}
	// The same machine with sudo but no terminal: sudo would exit before asking anything.
	if got := installArgv("linux", familyDeb, "/tmp/a.deb", hasProgs("apt", "sudo"), false, false); got != nil {
		t.Errorf("argv = %v, want none when the only helper has no terminal to prompt on", got)
	}
	if got := strings.Join(installArgv("linux", familyDeb, "/tmp/a.deb", hasProgs("apt", "sudo"), false, true), " "); got != "sudo apt -o APT::Sandbox::User=root install --yes /tmp/a.deb" {
		t.Errorf("argv = %q, want sudo used when a terminal can answer it", got)
	}
	if got := strings.Join(installArgv("linux", familyDeb, "/tmp/a.deb", hasProgs("apt"), true, false), " "); got != "apt -o APT::Sandbox::User=root install --yes /tmp/a.deb" {
		t.Errorf("argv = %q, want a root process to run the manager directly", got)
	}
}

// TestInstallArgvIgnoresWhatIsNotALinuxPackage: an archive, a script and a Windows setup are
// not apt's business, and a family this list has no entry for must fall back to the shell
// rather than to a guessed command.
func TestInstallArgvIgnoresWhatIsNotALinuxPackage(t *testing.T) {
	lookup := hasProgs("apt", "pkexec")
	for _, fam := range []string{"", familyWin, familyMac, familyPort} {
		if got := installArgv("linux", fam, "/tmp/x", lookup, false, true); got != nil {
			t.Errorf("family %q: argv = %v, want none", fam, got)
		}
	}
	if got := installArgv("windows", familyDeb, "C:/x.deb", lookup, false, true); got != nil {
		t.Errorf("argv = %v, want a Linux manager offered on Windows", got)
	}
}

// TestInstallHintQuotesThePath: the hint is meant to be pasted, so a folder with a space in
// it has to survive the paste, and a family with no manager must not be given one that is
// not installed. The pasted apt line keeps the sandbox option too: without it a package in
// a 0750 home prints apt's "unsandboxed as root" notice, which is the line that was reported.
func TestInstallHintQuotesThePath(t *testing.T) {
	if got := installHint("linux", familyDeb, "/home/me/My Packages/a.deb"); got != "sudo apt -o APT::Sandbox::User=root install --yes '/home/me/My Packages/a.deb'" {
		t.Errorf("hint = %q, want the path quoted after a manager this family has", got)
	}
	if got := installHint("linux", familyRpm, "/tmp/a.rpm"); !strings.HasPrefix(got, "sudo dnf ") {
		t.Errorf("hint = %q, want the rpm family to name an rpm manager", got)
	}
	if got := installHint("linux", "", "/tmp/a.tar.gz"); got != "sudo '/tmp/a.tar.gz'" {
		t.Errorf("hint = %q, want no program named for a file no manager takes", got)
	}
	if got := installHint("windows", familyWin, `C:\x.exe`); got != `C:\x.exe` {
		t.Errorf("hint = %q, want the plain path off Linux", got)
	}
	// A quote inside the name is escaped rather than left to end the quoting.
	if got := quoteShell("it's a.deb"); got != `'it'\''s a.deb'` {
		t.Errorf("quoteShell = %q, want the inner quote closed around", got)
	}
}

// TestInstallEnvSilencesADetachedApt: a manager nobody can answer must not be started in a
// mood to ask. The deb family is the one with dialogs of its own (a changed conffile), so it is
// the one told not to draw them, and only when the child has no terminal to draw them on -
// a person running the app from a shell should still get asked, and should still keep a
// DEBIAN_FRONTEND they set for themselves.
func TestInstallEnvSilencesADetachedApt(t *testing.T) {
	if got := installEnv(familyDeb, true); got != nil {
		t.Errorf("env = %q, want a child on a terminal to inherit ours", got)
	}
	if got := installEnv(familyRpm, false); got != nil {
		t.Errorf("env = %q, want nothing rewritten for a family with no such dialog", got)
	}
	if got := installEnv("", false); got != nil {
		t.Errorf("env = %q, want nothing rewritten for a file no manager takes", got)
	}
	joined := "\n" + strings.Join(installEnv(familyDeb, false), "\n") + "\n"
	if !strings.Contains(joined, "\nDEBIAN_FRONTEND=noninteractive\n") {
		t.Errorf("env = %q, want a detached deb install told to answer for itself", joined)
	}
}

// TestInstallErrorKeepsTheReason: the host's error line wants the command, and its log wants
// to know why the start failed. Losing either would leave one of them guessing.
func TestInstallErrorKeepsTheReason(t *testing.T) {
	why := errors.New("permission denied")
	ie := &InstallError{Path: "/tmp/a.deb", Command: "sudo apt install '/tmp/a.deb'", Err: why}
	if !errors.Is(ie, why) {
		t.Error("InstallError does not unwrap to the reason the start failed")
	}
	msg := ie.Error()
	if !strings.Contains(msg, "sudo apt install") || !strings.Contains(msg, "a.deb") {
		t.Errorf("Error = %q, want it to name both the file and the command", msg)
	}
	// With no reason behind it - the machine simply has no manager - the line still reads.
	if msg := (&InstallError{Path: "/tmp/a.deb", Command: "sudo apt install '/tmp/a.deb'"}).Error(); !strings.Contains(msg, "sudo apt install") {
		t.Errorf("Error = %q, want the command even when nothing failed to start", msg)
	}
}
