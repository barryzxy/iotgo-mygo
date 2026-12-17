package software

// This file decides how a landed package is actually installed, which is the half the
// release service says nothing about. It exists because handing a .deb to the desktop
// is not one action but three different ones depending on the machine, and because the
// way that works on most machines - asking the desktop for a default handler - is the
// way that fails on the ones nobody tested: a GNOME whose software centre is masked has
// no handler registered for application/x-debian-package, and answers with a sentence
// about a missing application rather than a package manager that was never asked.
//
// So on Linux the shelf names the manager itself. It picks one the machine really has
// (LookPath, not a guess from a distribution name), asks for root through a helper that can
// actually be answered from here, and only falls back to the shell for the families where the
// shell is the right answer: a .exe and a .pkg each mean "run this", not "install this with
// the tool over there".
//
// When nothing could be started, the failure carries the command a person can paste into
// a terminal. A shelf that says only "no application is registered" leaves them with
// nothing to do with that information; one that says which command installs which file
// has done its part, whoever is typing it.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
)

// linuxInstaller is one program that can take a package of one family. The list is
// ordered by preference rather than by family: the first entry whose program sits on this
// machine is the one that runs, so a Debian without apt (a container, an unusual
// derivative) still gets dpkg, and an rpm machine that knows neither dnf nor yum falls to
// zypper or rpm instead of being handed a command it does not have.
type linuxInstaller struct {
	family string
	prog   string
	// args is the command line with "%s" standing for the package path. Each manager
	// spells "do not ask me again" differently, so it belongs to the entry rather than
	// to a shared list: apt takes --yes, dnf --assumeyes, zypper --non-interactive.
	args []string
}

// linuxInstallers are the managers the shelf will run, best first within a family.
//
// dpkg and rpm sit last on purpose: they install the file in front of them and do not
// resolve dependencies, so they answer a machine that has no front end, not one that
// does. Arch's pacman is left out entirely - a PKGBUILD on this shelf is not a package
// pacman can install (see familyIDs), so offering it would be promising a run that fails.
//
// apt and apt-get are told to read the file as root. A landed package sits under the
// user's home, which Ubuntu creates 0750, and apt's download sandbox user _apt cannot
// open it there: apt then falls back to root anyway and prints a "N: ... unsandboxed as
// root" notice that reads like a failure to whoever sees it. Naming root as the sandbox
// user is that same fallback written down, without the notice. It only concerns the
// local file - the manager already runs as root to install it.
var linuxInstallers = []linuxInstaller{
	{familyDeb, "apt", []string{"-o", "APT::Sandbox::User=root", "install", "--yes", "%s"}},
	{familyDeb, "apt-get", []string{"-o", "APT::Sandbox::User=root", "install", "--yes", "%s"}},
	{familyDeb, "dpkg", []string{"-i", "%s"}},
	{familyRpm, "dnf", []string{"install", "--assumeyes", "%s"}},
	{familyRpm, "yum", []string{"install", "--assumeyes", "%s"}},
	{familyRpm, "zypper", []string{"--non-interactive", "install", "%s"}},
	{familyRpm, "rpm", []string{"-U", "%s"}},
	{familyApk, "apk", []string{"add", "%s"}},
}

// sudoers are the ways a desktop asks for root. pkexec is polkit's own prompt and needs no
// terminal, so it leads; the rest are for the machines that ship one of the others instead.
// None of them is invented here - the program has to be on the machine, which is what
// exec.LookPath is for.
//
// needsTTY marks the helpers that read the password from a terminal. Started from a launcher
// with none attached, sudo prints "a terminal is required to read the password" and gives up,
// so starting it there would be starting a command that cannot succeed: the shelf had better
// say the line to type in a terminal instead.
type sudoer struct {
	prog     string
	needsTTY bool
}

var sudoers = []sudoer{
	{"pkexec", false},
	{"sudo", true},
	{"doas", true},
}

// installArgv builds the command line that installs path, or answers nil when this
// machine has no manager for the family. Both the lookup and the two questions this process
// has to answer about itself - is it root, does it have a terminal - come from the caller so
// that a test can place a Debian with apt, a container with dpkg alone, and a desktop with
// neither, without touching the machine the suite runs on.
func installArgv(goos, family, path string, lookup func(string) (string, error), root, tty bool) []string {
	if goos != "linux" || family == "" {
		return nil
	}
	var pick *linuxInstaller
	for i := range linuxInstallers {
		if linuxInstallers[i].family != family {
			continue
		}
		if _, err := lookup(linuxInstallers[i].prog); err == nil {
			pick = &linuxInstallers[i]
			break
		}
	}
	if pick == nil {
		return nil
	}
	argv := make([]string, 0, len(pick.args)+3)
	if !root {
		sudo, err := findSudoer(lookup, tty)
		if err != nil {
			// No way to become root from this process: better to say which command to
			// type than to start a manager that will refuse the install.
			return nil
		}
		argv = append(argv, sudo)
	}
	argv = append(argv, pick.prog)
	for _, a := range pick.args {
		argv = append(argv, strings.ReplaceAll(a, "%s", path))
	}
	return argv
}

// findSudoer answers the first elevation helper this process can actually use, and an error
// when it has none.
func findSudoer(lookup func(string) (string, error), tty bool) (string, error) {
	for _, s := range sudoers {
		if s.needsTTY && !tty {
			continue
		}
		if _, err := lookup(s.prog); err == nil {
			return s.prog, nil
		}
	}
	return "", errors.New("no elevation helper")
}

// hasTerminal reports whether this process has a terminal to hand a password prompt to. The
// device is opened rather than inferred from stdin: a program started from a desktop launcher
// has /dev/null on its three standard streams and still has a terminal when one was launched
// under it, and a program run from a shell may have its stdin redirected while the terminal is
// exactly where sudo is going to look.
func hasTerminal() bool {
	f, err := os.OpenFile("/dev/tty", os.O_RDONLY, 0)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}

// installHint is the command a person types when the shelf could not start one: the same
// line installArgv would have run, with the path quoted so a folder name with a space in
// it survives the paste. A machine with no manager for this family gets the generic form,
// since naming a tool that is not installed is worse than naming none.
func installHint(goos, family, path string) string {
	if goos != "linux" {
		return path
	}
	var prog, args string
	for _, in := range linuxInstallers {
		if in.family == family {
			prog, args = in.prog, strings.Join(in.args, " ")
			break
		}
	}
	if prog == "" {
		return "sudo " + quoteShell(path)
	}
	return fmt.Sprintf("sudo %s %s", prog, strings.ReplaceAll(args, "%s", quoteShell(path)))
}

// installEnv is the environment the package manager starts with, or nil to hand it this
// process's own. Only a detached child of the deb family is rewritten: apt and dpkg choose
// their front end by looking at the streams they were given, and a child started from a
// launcher has streams nobody is watching - a dialog it draws there is an install that stops
// instead of finishing. --yes already covers apt's own confirmations; this covers the prompts
// dpkg opens for a changed conffile, which is what a person hits when reinstalling over a
// package they had edited. The desktop's own installers set the same thing for the same reason.
func installEnv(family string, tty bool) []string {
	if tty || family != familyDeb {
		return nil
	}
	return append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
}

// quoteShell wraps a path in single quotes for a POSIX shell. Names on this shelf come
// from the release service and are cleaned by SafeName, so a quote in one is unlikely;
// unlikely is not impossible, and the cheap answer is to close the quote around it
// rather than to trust a name that arrived over HTTP.
func quoteShell(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// InstallError says the shelf could not hand a package over, and carries the command that
// would have installed it. The page words that in its own language (Words.InstallHint), so
// this stays a fact rather than a sentence.
type InstallError struct {
	Path    string
	Command string
	Err     error
}

func (e *InstallError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("could not install %s: %v. Run this in a terminal: %s", filepath.Base(e.Path), e.Err, e.Command)
	}
	return fmt.Sprintf("could not install %s. Run this in a terminal: %s", filepath.Base(e.Path), e.Command)
}

// Unwrap keeps the reason the start failed reachable, since the command is only half of
// what a host's log wants about a failed install.
func (e *InstallError) Unwrap() error { return e.Err }

// InstallPackage hands a landed package to this machine.
//
// On Linux it runs the distribution's own package manager, because that is the one thing
// guaranteed to take the file the shelf just downloaded; elsewhere the shell already knows
// what to do with an .exe or a .pkg, and asking it is what the shelf has always done.
//
// The manager is started and left to run: the elevation prompt and, for apt, the download
// of any missing dependency, belong to the desktop rather than to this window, and a shelf
// that waited on them would look frozen for as long as an install takes. A start that fails
// outright - no such program, no way to become root - comes back as an InstallError naming
// the command to type by hand.
func InstallPackage(path string) error {
	if runtime.GOOS != "linux" {
		return mygo.Shell.OpenPath(path)
	}
	family := packageFamily(path)
	tty := hasTerminal()
	argv := installArgv(runtime.GOOS, family, path, exec.LookPath, os.Geteuid() == 0, tty)
	if argv == nil {
		// No manager could be named. The desktop may still know this file - an AppImage
		// the operator means to run, a machine with a software centre this list has not
		// heard of - so ask it before declaring the failure.
		if err := mygo.Shell.OpenPath(path); err == nil {
			return nil
		}
		return &InstallError{Path: path, Command: installHint(runtime.GOOS, family, path)}
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	// With a terminal the child is left attached to it, so an apt that asks for a password or
	// prints progress does so where the person who ran the app from a shell can answer.
	// Without one the output is dropped rather than piped: nobody is reading, and a full
	// unread pipe would stop a chatty manager halfway through. The elevation prompt of the
	// only helper that needs no terminal - pkexec - is drawn by the desktop either way.
	cmd.Env = installEnv(family, tty) // nil hands the child this environment unchanged
	if tty {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	}
	if err := cmd.Start(); err != nil {
		return &InstallError{Path: path, Command: strings.Join(argv, " "), Err: err}
	}
	// Reaped in the background so the manager does not outlive its parent as a zombie.
	go func() { _ = cmd.Wait() }()
	return nil
}
