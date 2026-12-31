package mcp

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Mode is what the program was started to be. The two are not exclusive in the
// binary - one program answers both - only in one run of it.
type Mode int

const (
	// ModeUI is the assistant: the windows come up, and the service listens on
	// loopback beside them. This is what running the program with no arguments
	// means, and what --gui says out loud.
	ModeUI Mode = iota
	// ModeStdio is the service alone, speaking MCP on stdin and stdout: the mode a
	// CI job or a tool that spawns its own subprocess uses. It cannot be "the
	// instance I already started", which is why it is not what the window offers.
	ModeStdio
)

// ErrBadArg says the command line asked for something this program does not do. It
// is refused rather than ignored: an assistant started with a typo'd --read-only and
// told nothing would be a tool that sends frames its operator believed were blocked.
var ErrBadArg = errors.New("unrecognised argument")

// Args is what the command line asked for. Every setting a flag can move is a
// pointer, because "nobody said" and "somebody said off" have to stay two different
// answers once they reach the settings file: a windowed run lays these over what it
// read from disk, and only the ones that are non-nil win.
type Args struct {
	Mode Mode
	// Help says --help or -h was passed, or that an argument was bad and the usage
	// belongs on the screen with the complaint.
	Help bool
	// Usage is the text Help asks for. It is built here rather than by the caller
	// so a flag cannot be added to the parser and left out of what it advertises.
	Usage string

	Enabled           *bool
	Port              *int
	ReadOnly          *bool
	NeedApproval      *bool
	MaxWaitMS         *int
	MinSendGapMS      *int
	CloseOnDisconnect *bool
	// Token is deliberately not a flag. A bearer string on the command line lands
	// in the process list and in whoever's shell history, and the whole point of it
	// is that it is not guessable: it is generated once and shown on the settings
	// page to be copied.
}

// Usage is --help: the branch's own headline and endpoints (appUsage) and then every
// flag the parser reads, in the order it reads them. The flag half lives beside the
// parser because that is the one arrangement where adding a flag and advertising it is
// the same edit; a single text file in app.go would let one of the two rot. defaultPort
// is the branch's row, read from Ports rather than typed in, so the number in the
// prose cannot move without the table noticing.
func Usage(appUsage string, defaultPort int) string {
	return appUsage + flagUsage(defaultPort)
}

// flagUsage is the flag half. The default port in its first line is filled from the
// table instead of being typed in: a number copied into prose is a number that can
// move without the prose noticing, which is the same reason the skill fills numbers
// into its brief rather than repeating the ones the service enforces.
func flagUsage(defaultPort int) string {
	return fmt.Sprintf(`  --mcp-port N                    the port the windowed service listens on (default %d)
  --mcp-off                       start without the service at all
  --read-only                     the agent may look and read, never touch the wire
  --approve                       every frame the agent sends waits for a person
  --max-wait MS                   the longest a send_and_wait may hold the wire
  --send-gap MS                   the smallest spacing between two of the agent's frames
  --close-on-leave                give the sessions back when the last agent disconnects
  -h, --help                      this text

A token is not a flag: the first run generates one and the settings page shows it
to be copied into the agent's configuration.`, defaultPort)
}

// ParseArgs reads the command line. Anything that is not a flag is left alone -
// MyGo looks among the same arguments for a deep link or a file this app was asked
// to open, and a path is not this parser's business. appUsage and defaultPort name
// the branch so the help text is its own; wait is the branch's engine bounds, so a
// flag cannot set a wait the core would silently move.
func ParseArgs(args []string, appUsage string, defaultPort int, wait WaitBounds) (out Args, err error) {
	out = Args{Usage: Usage(appUsage, defaultPort)}
	// Every complaint carries the list of the arguments the program does take, whoever
	// the complaint is about: a person who mistyped a port number has to reread the
	// line, and the flags beside it are where they will look for the right form.
	defer func() {
		if err != nil {
			out.Help = true
		}
	}()
	// A port and a wait are read as numbers, then checked by the same bounds the
	// service clamps to, so a flag cannot set a value the core would silently move.
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			continue
		}
		name, value, hasValue := strings.Cut(arg, "=")
		// next takes the value of a flag written as two arguments rather than one,
		// which is the form people type when they are not thinking about the tool.
		next := func(what string) (string, error) {
			if hasValue {
				return value, nil
			}
			if i+1 >= len(args) {
				return "", fmt.Errorf("%w: %s needs %s", ErrBadArg, name, what)
			}
			i++
			return args[i], nil
		}
		number := func(what string) (int, error) {
			raw, err := next(what)
			if err != nil {
				return 0, err
			}
			n, err := strconv.Atoi(strings.TrimSpace(raw))
			if err != nil {
				return 0, fmt.Errorf("%w: %s wants %s, got %q", ErrBadArg, name, what, raw)
			}
			return n, nil
		}
		switch name {
		case "--gui":
			out.Mode = ModeUI
		case "--mcp":
			out.Mode = ModeStdio
		case "-h", "--help":
			out.Help = true
		case "--mcp-off":
			out.Enabled = no()
		case "--read-only":
			out.ReadOnly = yes()
		case "--approve":
			out.NeedApproval = yes()
		case "--close-on-leave":
			out.CloseOnDisconnect = yes()
		case "--mcp-port":
			n, err := number("a port number")
			if err != nil {
				return out, err
			}
			out.Port = &n
		case "--max-wait":
			n, err := number("how many milliseconds")
			if err != nil {
				return out, err
			}
			out.MaxWaitMS = &n
		case "--send-gap":
			n, err := number("how many milliseconds")
			if err != nil {
				return out, err
			}
			out.MinSendGapMS = &n
		default:
			// Anything else that began with a hyphen is a flag this program does not
			// have. A path never reaches here: the guard at the top of the loop passed
			// it on.
			return out, fmt.Errorf("%w: %s", ErrBadArg, name)
		}
	}
	if out.Port != nil && (*out.Port < 1 || *out.Port > 65535) {
		return out, fmt.Errorf("%w: a port has to be between 1 and 65535, not %d", ErrBadArg, *out.Port)
	}
	if out.MaxWaitMS != nil {
		if *out.MaxWaitMS < wait.Least || *out.MaxWaitMS > wait.Most {
			return out, fmt.Errorf("%w: the longest wait is between %dms and %dms", ErrBadArg, wait.Least, wait.Most)
		}
	}
	if out.MinSendGapMS != nil && *out.MinSendGapMS < 0 {
		return out, fmt.Errorf("%w: a spacing cannot be negative", ErrBadArg)
	}
	return out, nil
}

// Apply lays what the command line said over options the caller already has.
// Unmentioned flags leave the value alone, which is the whole reason Args holds
// pointers.
func (a Args) Apply(o Options) Options {
	if a.Enabled != nil {
		o.Enabled = *a.Enabled
	}
	if a.ReadOnly != nil {
		o.ReadOnly = *a.ReadOnly
	}
	if a.NeedApproval != nil {
		o.NeedApproval = *a.NeedApproval
	}
	if a.CloseOnDisconnect != nil {
		o.CloseOnDisconnect = *a.CloseOnDisconnect
	}
	if a.Port != nil {
		o.Port = *a.Port
	}
	if a.MaxWaitMS != nil {
		o.MaxWaitMS = *a.MaxWaitMS
	}
	if a.MinSendGapMS != nil {
		o.MinSendGapMS = *a.MinSendGapMS
	}
	return o
}

// yes and no hand out pointers to the two constants, so each flag shares one value
// rather than allocating its own - the parser never lets anyone write through them.
func yes() *bool { on := true; return &on }
func no() *bool  { off := false; return &off }
