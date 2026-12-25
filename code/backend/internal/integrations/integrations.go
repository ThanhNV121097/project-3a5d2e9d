// Package integrations connects the one third party the site talks to: Google Calendar. An organizer who
// has locked a meetup presses "Create event and invite"; the server sends the browser to Google's consent
// screen, and on its return creates one event on the organizer's own primary calendar. No Google token is
// kept: the access token lives inside the callback and is dropped when it returns.
package integrations

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
)

const (
	googleAuthURL  = "https://accounts.google.com/o/oauth2/v2/auth"
	googleTokenURL = "https://oauth2.googleapis.com/token"
	googleAPIURL   = "https://www.googleapis.com/calendar/v3"

	// scope is the only permission asked: events of the organizer's own calendars.
	scope = "https://www.googleapis.com/auth/calendar.events"

	callbackPath = "/api/v1/integrations/google/callback"

	stateTTL     = 10 * time.Minute
	googleBudget = 10 * time.Second
	txTimeout    = 5 * time.Second
	maxStarts    = 10
)

// Sessions says which organizer account a request is signed in as. Only the organizer's session opens these
// routes: the admin cookie alone is the same as none.
type Sessions interface {
	Account(r *http.Request) (accountID string, ok bool, err error)
}

// Config is read once at start from the environment. An empty ClientID or ClientSecret makes the feature
// unavailable: the status says so and the start answers NOT_CONFIGURED, and Google is never called.
type Config struct {
	ClientID, ClientSecret, PublicURL string
	AuthURL, TokenURL, APIURL         string // Google's, unless overridden outside production
}

// ConfigFromEnv reads the keys and, outside production only, the test overrides of Google's addresses.
func ConfigFromEnv() Config {
	c := Config{
		ClientID:     strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")),
		ClientSecret: strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET")),
		PublicURL:    os.Getenv("APP_PUBLIC_URL"),
	}
	if os.Getenv("APP_ENV") != "production" {
		c.AuthURL = os.Getenv("GOOGLE_AUTH_URL")
		c.TokenURL = os.Getenv("GOOGLE_TOKEN_URL")
		c.APIURL = os.Getenv("GOOGLE_CALENDAR_API_URL")
	}
	return c
}

// Available is true exactly when both keys are set.
func (c Config) Available() bool { return c.ClientID != "" && c.ClientSecret != "" }

func (c Config) withDefaults() Config {
	c.PublicURL = strings.TrimRight(strings.TrimSpace(c.PublicURL), "/")
	if c.AuthURL == "" {
		c.AuthURL = googleAuthURL
	}
	if c.TokenURL == "" {
		c.TokenURL = googleTokenURL
	}
	if c.APIURL == "" {
		c.APIURL = googleAPIURL
	}
	return c
}

// allowHTTPLink says whether an event link over plain http is acceptable: only when Google's addresses were
// overridden for a test.
func (c Config) allowHTTPLink() bool { return c.APIURL != googleAPIURL }

// Deps is what Register needs. Starts defaults to 10 a hour per account; Timeout is Google's budget for the
// whole callback (token, insert and a possible read-back), 10 s when zero. Transport is the network the calls
// to Google go over, the default one when nil; a test puts a stand-in for Google there.
type Deps struct {
	Pool      *pgxpool.Pool
	Sessions  Sessions
	Config    Config
	Starts    *ratelimit.Limiter
	Timeout   time.Duration
	Transport http.RoundTripper
}

type handler struct {
	pool     *pgxpool.Pool
	sessions Sessions
	cfg      Config
	starts   *ratelimit.Limiter
	timeout  time.Duration
	client   *http.Client
}

// Register mounts the three routes (no /api: the edge strips it). The first two have a literal tail after
// /v1/meetups/{id}/, so ServeMux picks them over data's /v1/{collection}/{id}.
func Register(mux *http.ServeMux, d Deps) {
	h := &handler{pool: d.Pool, sessions: d.Sessions, cfg: d.Config.withDefaults(), starts: d.Starts, timeout: d.Timeout}
	if h.starts == nil {
		h.starts = ratelimit.New(maxStarts, time.Hour)
	}
	if h.timeout <= 0 {
		h.timeout = googleBudget
	}
	// Google's answers are never followed to another address.
	h.client = &http.Client{
		Transport:     d.Transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	mux.HandleFunc("GET /v1/meetups/{id}/calendar-event", h.status)
	mux.HandleFunc("POST /v1/meetups/{id}/calendar-event", h.start)
	mux.HandleFunc("GET /v1/integrations/google/callback", h.callback)
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "request_id", w.Header().Get(apikit.RequestIDHeader), "path", r.URL.Path, "err", err)
	}
	apikit.Fail(w, r, err)
}

func noStore(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Add("Vary", "Cookie")
}

// organizer answers the signed-in account, or writes the refusal and says false.
func (h *handler) organizer(w http.ResponseWriter, r *http.Request) (string, bool) {
	account, ok, err := h.sessions.Account(r)
	if err != nil {
		fail(w, r, err)
		return "", false
	}
	if !ok {
		apikit.Write(w, r, apikit.Unauthenticated())
		return "", false
	}
	return account, true
}

// noQuery refuses a query parameter: these routes define none.
func noQuery(r *http.Request) error {
	var bad []apikit.Detail
	for k := range r.URL.Query() {
		bad = append(bad, apikit.Detail{Field: k, Code: "UNKNOWN_PARAMETER", Message: "This route takes no such parameter."})
	}
	if len(bad) == 0 {
		return nil
	}
	return apikit.Invalid(bad...)
}

var hostPattern = regexp.MustCompile(`^[A-Za-z0-9.-]+(:[0-9]{1,5})?$`)

// base is the site's public address without a trailing slash: APP_PUBLIC_URL, else the forwarded host and
// scheme (else the request's own). The start and the callback derive it the same way, because Google refuses
// an exchange whose redirect_uri differs from the one it was sent.
func (h *handler) base(r *http.Request) (string, error) {
	if h.cfg.PublicURL != "" {
		return h.cfg.PublicURL, nil
	}
	proto := "http"
	if r.TLS != nil {
		proto = "https"
	}
	if p := first(r.Header.Get("X-Forwarded-Proto")); p == "http" || p == "https" {
		proto = p
	}
	host := first(r.Header.Get("X-Forwarded-Host"))
	if host == "" {
		host = r.Host
	}
	if !hostPattern.MatchString(host) {
		return "", errors.New("the request's host is not usable as the site's address")
	}
	return proto + "://" + host, nil
}

func first(v string) string {
	v, _, _ = strings.Cut(v, ",")
	return strings.TrimSpace(v)
}
