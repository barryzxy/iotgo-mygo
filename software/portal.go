package software

// The shelf's reader for a release service: the three calls a front page needs,
// and the rules about what may be sent along with each of them.
//
// It lives here rather than in each desktop's auth package because the shelf's
// judgement is what shapes the calls - which reads are public, which one is paid
// for with a session, and how a refusal is retried - and six applications that
// copy those rules will eventually copy them differently. A host contributes only
// where its service is, whether anybody is signed in, and the token for this
// moment; it keeps its session, its login flow and its refresh, and this file
// never holds a credential between calls.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// The three endpoints a release service answers for a shelf. They are the
// service's own paths, repeated here because the shelf is the only reader this
// package is written for.
const (
	portalAppsPath    = "/api/v1/portal/apps"
	portalCatalogPath = "/api/v1/portal/catalog"
	portalTicketPath  = "/api/v1/portal/download-ticket"
)

// portalReadLimit bounds a shelf read. The two answers are a list of applications
// and a page of releases - kilobytes, not packages - so a body that keeps coming
// is a broken answer rather than a slow one, and the page is better off showing
// that than holding the window's memory.
const portalReadLimit = 4 << 20

// errNoPortalHost says the shelf has no service to ask. It is a configuration
// answer rather than a network one, so it is worded here instead of letting a
// request go out against an empty address - which is how a session ends up at a
// stranger's host.
var errNoPortalHost = errors.New("the release service has no address")

// Origin is the "https://host" part of an address, and "" for anything that is
// not one. A host derives the release service from the address its own updates
// come from, and the shelf compares the two origins before it fetches a package,
// so both halves ask for it the same way.
//
// A value that cannot be read as an address is answered with nothing rather than
// with a guess: the shelf turns that into "there is no service", which is true
// enough to act on, while a half-parsed host would silently send a session to it.
func Origin(raw string) string { return origin(raw) }

// PortalOptions are the three things a host has that the shelf cannot make: where
// its release service is, whether anybody is signed in, and the token to ask
// under. All of them are read at the moment of sending rather than captured, so a
// login that happens while the window is open is in the next read.
type PortalOptions struct {
	// BaseURL answers with the release service's own origin, "https://host" and
	// nothing under it. It is a function because the answer can move while the
	// shelf is alive - an operator who edits the update address in settings should
	// not have to rebuild the page for the shelf to notice.
	BaseURL func() string

	// LoggedIn says whether there is a session to send. The shelf needs the truth
	// rather than a token: an open package may be promised to somebody who has not
	// signed in, and a guarded one must point at the sign-in box instead of
	// starting a transfer that will be turned away.
	LoggedIn func() bool

	// Token returns the current bearer token, or "" when there is none.
	Token func() string

	// HTTP is the client the calls go out on. Unset gets a thirty second one:
	// these are catalogue reads and a ticket rather than the package itself, and a
	// window that waits forever on a dead host is a worse answer than a timeout.
	// The package download does not use it - see Fetch.
	HTTP *http.Client
}

// Portal reads a release service on the shelf's behalf. It satisfies Cloud, so a
// host can pass it straight to Options.Cloud, and it holds no state of its own:
// everything it does is decided by the three closures it was given.
type Portal struct{ o PortalOptions }

// NewPortal wraps a host's session as the shelf's reader. A Portal built without
// a BaseURL is not a mistake to crash on - it answers that there is no service,
// which is what the page says when the operator has not configured one.
func NewPortal(o PortalOptions) *Portal {
	if o.HTTP == nil {
		o.HTTP = &http.Client{Timeout: 30 * time.Second}
	}
	return &Portal{o: o}
}

// IsLoggedIn is the host's answer, passed through: a shelf that was never told how
// to ask assumes nobody is signed in, which is the refusal it can say out loud.
func (p *Portal) IsLoggedIn() bool { return p.o.LoggedIn != nil && p.o.LoggedIn() }

func (p *Portal) base() string {
	if p.o.BaseURL == nil {
		return ""
	}
	return Origin(p.o.BaseURL())
}

// token is the session at the moment of sending, which is the only time it is
// ever read.
func (p *Portal) token() string {
	if p.o.Token == nil {
		return ""
	}
	return p.o.Token()
}

// Apps asks for the applications the service hosts, with the download counts the
// front page shows beside each of them. The answer is the service's own JSON;
// ParseApps reads it into the shelf's shapes.
func (p *Portal) Apps() (json.RawMessage, error) {
	return p.get(portalAppsPath, nil)
}

// Catalog asks for one page of the release stream, narrowed to an application and
// a platform when those are given. An empty page or size leaves the choice to the
// service, which is what the service's own front page does with the same keys.
func (p *Portal) Catalog(app, target string, page, pageSize int) (json.RawMessage, error) {
	q := url.Values{}
	if app != "" {
		q.Set("app", app)
	}
	if target != "" {
		q.Set("target", target)
	}
	if page > 0 {
		q.Set("page", strconv.Itoa(page))
	}
	if pageSize > 0 {
		q.Set("pageSize", strconv.Itoa(pageSize))
	}
	return p.get(portalCatalogPath, q)
}

// get asks the release service once with the session and again as anybody would
// when it turns the session down. The shelf's reads belong to the platform rather
// than to one account - they are the same pages a browser shows without a login -
// so a refusal is taken as being about the token, not about the answer, and the
// retry goes out clean. Retrying a refusal as an error would instead sign an
// operator out over somebody else's download page.
func (p *Portal) get(path string, q url.Values) (json.RawMessage, error) {
	base := p.base()
	if base == "" {
		return nil, errNoPortalHost
	}
	data, refused, err := p.send(http.MethodGet, base+path, q, nil, p.token())
	if refused {
		data, _, err = p.send(http.MethodGet, base+path, q, nil, "")
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return json.RawMessage("null"), nil
	}
	return data, nil
}

// Ticket asks the service for one guarded artifact's address, under the session.
// The catalogued address of a package the service guards comes back empty on
// purpose - handing out a link anyone could open would put the gate in the client
// instead of the server - so the address is only written down once the service has
// agreed to the download. The ticket is bound to that one artifact and expires in
// minutes, which is why the file is then fetched with nothing attached to the
// request rather than with the session in a query string a proxy would keep.
func (p *Portal) Ticket(app string, id uint) (string, error) {
	base := p.base()
	if base == "" {
		return "", errNoPortalHost
	}
	if id == 0 {
		return "", errors.New("the artifact has no id")
	}
	token := p.token()
	if token == "" {
		return "", errors.New("not logged in")
	}
	body, err := json.Marshal(map[string]any{"id": id, "app": app})
	if err != nil {
		return "", err
	}
	data, _, err := p.send(http.MethodPost, base+portalTicketPath, nil, body, token)
	if err != nil {
		return "", err
	}
	var got struct {
		URL string `json:"url"`
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &got); err != nil {
			return "", fmt.Errorf("parse download ticket: %w", err)
		}
	}
	if strings.TrimSpace(got.URL) == "" {
		return "", errors.New("the release service returned no address")
	}
	return got.URL, nil
}

// send makes one call and says what came back, along with whether the refusal was
// about the session - the one piece of judgement its caller cannot make from an
// error string, because it decides whether asking again anonymously is worth the
// round trip.
func (p *Portal) send(method, u string, q url.Values, body []byte, token string) (json.RawMessage, bool, error) {
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequest(method, u, bytes.NewReader(body))
	if err != nil {
		return nil, false, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := p.o.HTTP.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, portalReadLimit))

	var env portalEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, refusedSession(resp.StatusCode, 0), fmt.Errorf("invalid response (HTTP %d): %s", resp.StatusCode, snippet(raw))
	}
	if !env.ok() {
		return nil, refusedSession(resp.StatusCode, env.Code), errors.New(env.failMsg())
	}
	return env.Data, refusedSession(resp.StatusCode, env.Code), nil
}

// portalEnvelope is the {code, message, data} wrapper the platform answers with.
type portalEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (env portalEnvelope) ok() bool {
	return env.Code == 0 && (env.Message == "" || strings.EqualFold(env.Message, "success"))
}

// failMsg is the service's own message for a call that did not succeed, or its
// code when it said nothing at all.
func (env portalEnvelope) failMsg() string {
	if env.Message == "" {
		return fmt.Sprintf("code=%d", env.Code)
	}
	return env.Message
}

// refusedSession answers whether a refusal was about the session. Either half of
// an answer can carry it - the platform speaks in its envelope, and the HTTP layer
// says the same thing over it - so a caller that watched only one of the two would
// go on sending a token the service had already turned down.
func refusedSession(status, code int) bool {
	return status == http.StatusUnauthorized || code == http.StatusUnauthorized
}

// snippet is a short piece of a body, for an error that has to name what came back
// without pasting a whole unexpected document into the page's one-line message.
func snippet(raw []byte) string {
	s := strings.TrimSpace(string(raw))
	if len(s) > 200 {
		return s[:200] + "…"
	}
	if s == "" {
		return "empty body"
	}
	return s
}
