package mcp

import (
	"bytes"
	"encoding/json"
	"strings"
)

// This file owns the mechanism behind the two texts that have to survive being
// copied out of the program: the configuration block an AI tool reads to get in, and
// the template-fill for the brief. The brief's prose itself (skilldoc.md) and the
// server's own instructions stay in the branch - they are the words that differ per
// assistant. What lives here is the shape that does not.

// setupFile is the shape most AI tools accept for a streamable HTTP server: the
// key names differ per tool, the meaning does not. Kept as a struct rather than a
// hand-written string so an address holding a backslash or a quote cannot break
// the JSON an operator pastes.
type setupFile struct {
	Servers map[string]setupServer `json:"mcpServers"`
}

// setupServer is one entry of that map. Headers carries the bearer token because
// the service refuses every request that arrives without it - there is no query
// string fallback, and an agent configured that way reads as a dead listener.
type setupServer struct {
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

// TokenPlaceholder stands in for an empty token. Handing out "Authorization":
// "Bearer " would look like a working config and then fail on every call, which is
// the worst kind of failure to debug; an instruction in its place fails at a glance.
const TokenPlaceholder = "<paste-the-token-from-settings>"

// SetupJSON is the configuration block to paste into an AI tool. name keys the
// entry (the branch's ServerName) so a config filed under it matches what the server
// announces. url is the entry the transport registered - empty on a stdio run, in
// which case the branch's default port is named so the text still says where to
// knock. An empty token becomes TokenPlaceholder rather than a working-looking blank.
func SetupJSON(name, url, token string) string {
	url = FirstNonEmpty(url, URL(DefaultPort(name)))
	if token == "" {
		token = TokenPlaceholder
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	// The token is operator data, and SetEscapeHTML would turn a "<" into <, which
	// reads as damage in a config rather than as a bracketed instruction.
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	// Encode never fails on these types (strings and a map of strings), so the
	// error is not worth a return value the caller would only discard.
	_ = enc.Encode(setupFile{Servers: map[string]setupServer{
		name: {
			URL: url,
			Headers: map[string]string{
				"Authorization": "Bearer " + token,
			},
		},
	}})
	return strings.TrimRight(buf.String(), "\n")
}

// FillSkillDoc fills the branch's skilldoc.md with the numbers and words of this
// run. Every value is passed in already resolved so the skeleton never reaches for a
// branch's ServerName or timings: a number copied into a document is a number that can
// be changed without the document noticing, so the branch fills it from the code that
// enforces it and hands it here.
func FillSkillDoc(tmpl, name, url, token, setup, minutes, instructions string) string {
	return strings.NewReplacer(
		"{{server}}", name,
		"{{url}}", url,
		"{{token}}", token,
		"{{setup}}", setup,
		"{{minutes}}", minutes,
		"{{instructions}}", strings.TrimRight(instructions, "\n"),
	).Replace(tmpl)
}

// FirstNonEmpty keeps the copied text honest about the case it cannot answer for:
// with nothing listening there is no real address to hand out, so the port the
// service defaults to is named rather than an empty string.
func FirstNonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
