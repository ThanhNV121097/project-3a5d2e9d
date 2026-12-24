package data

import (
	"context"
	"crypto/sha256"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/ratelimit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/upload"
)

const (
	requestTimeout = 10 * time.Second
	uploadTimeout  = 30 * time.Second
	addsPerHour    = 20
)

// Credentials is all this package knows of the other two credential families.
// The admin and auth stories supply it; until they do the server uses
// NoCredentials, under which every write answers 401.
type Credentials interface {
	// IsAdmin reports whether the request carries the admin session.
	IsAdmin(r *http.Request) (bool, error)
	// Account reports the organizer account the request is signed in as.
	Account(r *http.Request) (accountID string, ok bool, err error)
}

// NoCredentials knows nobody: no admin, no organizer.
type NoCredentials struct{}

// IsAdmin is always false.
func (NoCredentials) IsAdmin(*http.Request) (bool, error) { return false, nil }

// Account is always signed out.
func (NoCredentials) Account(*http.Request) (string, bool, error) { return "", false, nil }

// Deps is what Register needs.
type Deps struct {
	Pool  *pgxpool.Pool
	Creds Credentials
	// Adds is the one allowance of public adds per client address; the
	// meetups story's RSVP that creates an answer shares it.
	Adds   *ratelimit.Limiter
	Upload upload.Store
	// Writers replace the baseline write of a collection by name.
	Writers map[string]Writer
	// GuestAdd, when set, answers a visitor's POST /v1/responses (the body
	// already read) instead of the baseline add; the meetups story owns it.
	GuestAdd func(w http.ResponseWriter, r *http.Request, b map[string]any)
	// GuestOrder, when set, answers a cart posted to /v1/orders (the body
	// already read) instead of the baseline add; the orders story owns it. The
	// admin's flat single-line form stays with the baseline writer.
	GuestOrder func(w http.ResponseWriter, r *http.Request, b map[string]any)
}

type api struct {
	store   *Store
	creds   Credentials
	adds    *ratelimit.Limiter
	up      upload.Store
	writers map[string]Writer
	guest   func(w http.ResponseWriter, r *http.Request, b map[string]any)
	cart    func(w http.ResponseWriter, r *http.Request, b map[string]any)
}

// Register mounts the routes of the data module on mux (paths without /api:
// the edge strips it).
func Register(mux *http.ServeMux, d Deps) {
	a := &api{store: NewStore(d.Pool), creds: d.Creds, adds: d.Adds, up: d.Upload, writers: map[string]Writer{}, guest: d.GuestAdd, cart: d.GuestOrder}
	if a.creds == nil {
		a.creds = NoCredentials{}
	}
	if a.adds == nil {
		a.adds = ratelimit.New(addsPerHour, time.Hour)
	}
	for name, c := range collections {
		a.writers[name] = baseWriter{s: a.store, c: c}
	}
	for name, w := range d.Writers {
		a.writers[name] = w
	}
	mux.HandleFunc("GET /v1/{collection}", a.list)
	mux.HandleFunc("POST /v1/{collection}", a.create)
	mux.HandleFunc("GET /v1/{collection}/{id}", a.one)
	mux.HandleFunc("PUT /v1/{collection}/{id}", a.replace)
	mux.HandleFunc("DELETE /v1/{collection}/{id}", a.remove)
	mux.HandleFunc("POST /v1/uploads", a.uploadPicture)
	mux.Handle("GET /v1/files/{name}", a.up.Files())
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	if e := apikit.Classify(err); e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "request_id", w.Header().Get(apikit.RequestIDHeader), "method", r.Method, "path", r.URL.Path, "err", err)
	}
	apikit.Fail(w, r, err)
}

func (a *api) collection(w http.ResponseWriter, r *http.Request) (*collection, bool) {
	c := collections[r.PathValue("collection")]
	if c == nil {
		apikit.Write(w, r, apikit.NotFound())
	}
	return c, c != nil
}

// caller resolves who is asking: admin session first, then the organizer
// session, then (for the two collections a guest owns rows of) the edit token.
func (a *api) caller(ctx context.Context, r *http.Request, c *collection) (Caller, error) {
	var out Caller
	admin, err := a.creds.IsAdmin(r)
	if err != nil {
		return out, err
	}
	if out.Admin = admin; admin {
		return out, nil
	}
	id, ok, err := a.creds.Account(r)
	if err != nil {
		return out, err
	}
	if ok {
		out.AccountID = id
	}
	token := r.Header.Get("X-Edit-Token")
	if token == "" || (c.Name != "responses" && c.Name != "orders") {
		return out, nil
	}
	sum := sha256.Sum256([]byte(token))
	rows, err := a.store.db.Query(ctx, "SELECT id::text FROM meetup_people WHERE edit_token_hash = $1", sum[:])
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var pid string
		if err := rows.Scan(&pid); err != nil {
			return out, err
		}
		out.PersonIDs = append(out.PersonIDs, pid)
	}
	return out, rows.Err()
}

// requireAdmin answers 401 with no session, 403 with an organizer's, and
// reports whether the request may go on.
func (a *api) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	admin, err := a.creds.IsAdmin(r)
	if err != nil {
		fail(w, r, err)
		return false
	}
	if admin {
		return true
	}
	if _, ok, err := a.creds.Account(r); err != nil {
		fail(w, r, err)
	} else if ok {
		apikit.Write(w, r, apikit.E(http.StatusForbidden, apikit.CodeDenied, "Only the owner can do this."))
	} else {
		apikit.Write(w, r, apikit.Unauthenticated())
	}
	return false
}

func (a *api) list(w http.ResponseWriter, r *http.Request) {
	c, ok := a.collection(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	caller, err := a.caller(ctx, r, c)
	if err != nil {
		fail(w, r, err)
		return
	}
	page, err := a.store.List(ctx, c, caller, r.URL.Query())
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, page)
}

func (a *api) one(w http.ResponseWriter, r *http.Request) {
	c, ok := a.collection(w, r)
	if !ok {
		return
	}
	var code *string
	var bad problems
	for k, v := range r.URL.Query() {
		if k == "code" && c.Name == "meetups" {
			code = &v[0]
			continue
		}
		bad.add(k, "UNKNOWN_PARAMETER", "This route takes no such parameter.")
	}
	if err := bad.err(); err != nil {
		fail(w, r, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	caller, err := a.caller(ctx, r, c)
	if err != nil {
		fail(w, r, err)
		return
	}
	rec, err := a.store.One(ctx, c, caller, r.PathValue("id"), code)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, rec)
}

func (a *api) create(w http.ResponseWriter, r *http.Request) {
	c, ok := a.collection(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	admin, err := a.creds.IsAdmin(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	public := c.Name == "responses" || c.Name == "orders"
	if !admin && !public {
		a.requireAdmin(w, r)
		return
	}
	b, err := readBody(w, r)
	if err != nil {
		fail(w, r, err)
		return
	}
	if c.Name == "orders" && (!admin || hasLines(b)) {
		if a.cart != nil {
			a.cart(w, r, b)
			return
		}
		a.addOrder(ctx, w, r, b, admin)
		return
	}
	if c.Name == "responses" && !admin {
		if a.guest != nil {
			a.guest(w, r, b)
			return
		}
		a.addResponse(ctx, w, r, b)
		return
	}
	id, err := a.writers[c.Name].Create(ctx, b)
	if err != nil {
		fail(w, r, err)
		return
	}
	rec, err := a.store.One(ctx, c, Caller{Admin: true}, id, nil)
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/v1/"+c.Name+"/"+id)
	apikit.JSON(w, http.StatusCreated, rec)
}

// allow counts one public add against the caller's address; it answers 429
// itself when the allowance is spent.
func (a *api) allow(w http.ResponseWriter, r *http.Request) bool {
	ok, wait := a.adds.Allow(ratelimit.ClientIP(r))
	if ok {
		return true
	}
	secs := max(1, int(math.Ceil(wait.Seconds())))
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	apikit.Write(w, r, apikit.E(http.StatusTooManyRequests, apikit.CodeRateLimited,
		"Too many requests from this address. Try again in "+strconv.Itoa((secs+59)/60)+" minute(s)."))
	return false
}

// addResponse is a visitor's survey answer: (A) checks that need no database,
// (B) the allowance, (C) the transaction.
func (a *api) addResponse(ctx context.Context, w http.ResponseWriter, r *http.Request, b body) {
	ck, err := parseAddResponse(b)
	if err != nil {
		fail(w, r, err)
		return
	}
	if !a.allow(w, r) {
		return
	}
	id, err := a.store.AddResponse(ctx, ck)
	if err != nil {
		fail(w, r, err)
		return
	}
	rec, err := a.store.Created(ctx, collections["responses"], id)
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/v1/responses/"+id)
	apikit.JSON(w, http.StatusCreated, rec)
}

// addOrder is a cart of 1 to 20 lines, stored all or none. The owner's is not
// counted against the allowance.
func (a *api) addOrder(ctx context.Context, w http.ResponseWriter, r *http.Request, b body, admin bool) {
	in, err := parseAddOrder(b)
	if err != nil {
		fail(w, r, err)
		return
	}
	if !admin && !a.allow(w, r) {
		return
	}
	ids, err := a.store.AddOrder(ctx, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	items := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		rec, err := a.store.Created(ctx, collections["orders"], id)
		if err != nil {
			fail(w, r, err)
			return
		}
		items = append(items, rec)
	}
	w.Header().Set("Location", "/v1/orders/"+ids[0])
	apikit.JSON(w, http.StatusCreated, map[string]any{"items": items})
}

func (a *api) replace(w http.ResponseWriter, r *http.Request) {
	c, ok := a.collection(w, r)
	if !ok || !a.requireAdmin(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	b, err := readBody(w, r)
	if err != nil {
		fail(w, r, err)
		return
	}
	id := r.PathValue("id")
	if err := a.writers[c.Name].Replace(ctx, id, b); err != nil {
		fail(w, r, err)
		return
	}
	rec, err := a.store.One(ctx, c, Caller{Admin: true}, id, nil)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, rec)
}

func (a *api) remove(w http.ResponseWriter, r *http.Request) {
	c, ok := a.collection(w, r)
	if !ok || !a.requireAdmin(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	if err := a.writers[c.Name].Delete(ctx, r.PathValue("id")); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) uploadPicture(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), uploadTimeout)
	defer cancel()
	saved, err := a.up.FromRequest(w, r.WithContext(ctx), "file")
	switch {
	case err == nil:
		apikit.JSON(w, http.StatusCreated, map[string]string{"url": saved.URL})
	case errors.Is(err, upload.ErrTooLarge):
		fail(w, r, invalid("file", "OUT_OF_RANGE", err.Error()))
	case errors.Is(err, upload.ErrType):
		fail(w, r, invalid("file", "INVALID_FORMAT", err.Error()))
	case errors.Is(err, http.ErrMissingFile), errors.Is(err, http.ErrNotMultipart), strings.HasPrefix(err.Error(), "multipart:"):
		fail(w, r, invalid("file", "REQUIRED", "Send a picture in the form field \"file\"."))
	default:
		fail(w, r, err)
	}
}
