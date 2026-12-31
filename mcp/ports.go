package mcp

import (
	"fmt"
	"strconv"
	"strings"
)

// Ports is the family's port table: the number each assistant on this bench asks
// for when nobody told it otherwise. One row per program, because two of these
// services fighting over one port is a failure neither can explain from the inside -
// the one that bound second says nothing, and the operator is left reading a switch
// that is up with nobody listening, which is the exact confusion the status tool
// exists to remove.
//
// This map is the single authority for the whole family. Joining means adding your
// row here; a branch no longer keeps its own copy, so claiming a number is visible
// from every assistant at once. Numbers are in 2768x because that is high enough to
// miss 8080/3000, which a bench machine keeps busy with the next tool, and low enough
// to stay out of the range the operating system hands out at random.
var Ports = map[string]int{
	"iotgo-serial":  27681,
	"iotgo-network": 27682,
	"iotgo-modbus":  27683,
}

// DefaultPort is a branch's row in the table, read through the name it declares in
// its own app.go. A name with no row yields zero, which is a listener on a random
// port and a skill that teaches an agent to knock somewhere else - so a branch's
// port test calls CheckPortRow to fail the build rather than let it run.
func DefaultPort(name string) int { return Ports[name] }

// CheckPortRow is the shared port-table guard a branch's port test calls with its
// own name. It fails when the branch has no row, and when any two rows in the family
// share a number - the collision a branch cannot see from inside its own copy.
func CheckPortRow(name string) error {
	if _, ok := Ports[name]; !ok {
		return fmt.Errorf("mcp: no port row for %q in the family table", name)
	}
	seen := map[int]string{}
	for other, port := range Ports {
		if prev, dup := seen[port]; dup {
			return fmt.Errorf("mcp: %s and %s both claim port %d", prev, other, port)
		}
		seen[port] = other
	}
	return nil
}

// DocsAgreeWithPort fails when a doc does not name this branch's default port. It
// exists so the comparison lives in one place instead of every branch rewriting it:
// a number copied into prose is a number that can move without the prose noticing,
// so --help and the skill brief are checked against the table here.
func DocsAgreeWithPort(name string, docs ...[]byte) error {
	port := DefaultPort(name)
	if port <= 0 {
		return fmt.Errorf("mcp: %q has no usable port row", name)
	}
	want := strconv.Itoa(port)
	for i, doc := range docs {
		if !strings.Contains(string(doc), want) {
			return fmt.Errorf("mcp: doc %d for %s does not name port %s", i, name, want)
		}
	}
	return nil
}
