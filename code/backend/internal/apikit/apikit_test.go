package apikit

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
	"testing"
)

// pgErr stands in for pgconn.PgError and pq.Error: both carry SQLState().
type pgErr struct{ code string }

func (e *pgErr) Error() string    { return "ERROR: something (SQLSTATE " + e.code + ")" }
func (e *pgErr) SQLState() string { return e.code }

func answer(t *testing.T, h http.Handler, method, target string, body string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func code(out map[string]any) string {
	e, _ := out["error"].(map[string]any)
	s, _ := e["code"].(string)
	return s
}

// Run a1fd7e47 and run e87d8873 both answered 500 for a database that refused
// the connection; the contract says 503 UNAVAILABLE, and 500 for a query that
// reached the database and failed.
func TestARefusedDatabaseIs503AndAFailedQueryIs500(t *testing.T) {
	refused := &net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("connect", syscall.ECONNREFUSED)}
	for name, c := range map[string]struct {
		err    error
		status int
		code   string
	}{
		"refused":           {fmt.Errorf("failed to connect to `host=db`: %w", refused), 503, CodeUnavailable},
		"admin shutdown":    {&pgErr{"57P01"}, 503, CodeUnavailable},
		"connection failed": {fmt.Errorf("query: %w", &pgErr{"08006"}), 503, CodeUnavailable},
		"closed pool":       {errors.New("closed pool"), 503, CodeUnavailable},
		"conn done":         {sql.ErrConnDone, 503, CodeUnavailable},
		"syntax error":      {&pgErr{"42601"}, 500, CodeInternal},
		"anything":          {errors.New("boom"), 500, CodeInternal},
		"no rows":           {fmt.Errorf("product: %w", sql.ErrNoRows), 404, CodeNotFound},
		"unique":            {&pgErr{"23505"}, 409, CodeConflict},
		"check":             {&pgErr{"23514"}, 422, CodeValidation},
		"own error":         {fmt.Errorf("wrapped: %w", Unauthenticated()), 401, CodeUnauth},
	} {
		e := Classify(c.err)
		if e.Status != c.status || e.Code != c.code {
			t.Errorf("%s: %d %s, want %d %s", name, e.Status, e.Code, c.status, c.code)
		}
	}
	// And a 500 carries nothing of the error.
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { Fail(w, r, errors.New("password=hunter2")) })
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/v1/x", nil))
	if strings.Contains(rec.Body.String(), "hunter2") {
		t.Errorf("a 500 told the caller what failed: %s", rec.Body)
	}
}

func TestTheHealthCheckIsTheContractsJSON(t *testing.T) {
	status, out := answer(t, Health(func(context.Context) error { return nil }), "GET", "/healthz", "")
	if status != 200 || out["status"] != "ok" {
		t.Errorf("healthy: %d %v", status, out)
	}
	status, out = answer(t, Health(func(context.Context) error { return syscall.ECONNREFUSED }), "GET", "/healthz", "")
	if status != 503 || code(out) != CodeUnavailable {
		t.Errorf("database down: %d %v", status, out)
	}
	// It waits HealthTimeout and no longer.
	status, _ = answer(t, Health(func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }), "GET", "/healthz", "")
	if status != 503 {
		t.Errorf("a ping that never answers: %d", status)
	}
}

// Go's ServeMux answers /v1/files/..%2Fsecret with a redirect to the cleaned
// path; the contract says 404, and the guard answers before the mux is asked.
func TestAPathThatClimbsIsNotFoundAndNeverARedirect(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/files/{name}", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("GET /v1/products/", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	h := PathGuard(mux)
	for _, p := range []string{
		"/v1/files/..%2Fsecret", "/v1/files/%2e%2e/secret", "/v1/files/../secret",
		"/v1/files/./x", "/v1/files//x", "/v1/files/a%5Cb", "/v1/files/%2E%2E",
	} {
		if status, out := answer(t, h, "GET", p, ""); status != 404 || code(out) != CodeNotFound {
			t.Errorf("%s: %d %v, want 404 NOT_FOUND", p, status, out)
		}
	}
	for _, p := range []string{"/v1/files/candle.webp", "/v1/files/n%E1%BA%BFn-l%C3%A1", "/v1/products/", "/v1/files/a.b..c"} {
		if status, _ := answer(t, h, "GET", p, ""); status != 200 {
			t.Errorf("%s: %d, a plain path refused", p, status)
		}
	}
}

func TestAFieldTheContractDoesNotDefineIsRefusedAndNamed(t *testing.T) {
	type order struct {
		Name string `json:"name"`
		Qty  int    `json:"qty"`
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var o order
		if e := Decode(w, r, &o); e != nil {
			Write(w, r, e)
			return
		}
		JSON(w, 201, o)
	})
	if status, _ := answer(t, h, "POST", "/v1/orders", `{"name":"An","qty":2}`); status != 201 {
		t.Errorf("a good body: %d", status)
	}
	status, out := answer(t, h, "POST", "/v1/orders", `{"name":"An","price":1}`)
	details, _ := out["error"].(map[string]any)["details"].([]any)
	if status != 400 || code(out) != CodeMalformed || len(details) != 1 ||
		details[0].(map[string]any)["field"] != "price" || details[0].(map[string]any)["code"] != "UNKNOWN_FIELD" {
		t.Errorf("an unknown field: %d %v", status, out)
	}
	for _, b := range []string{``, `{"qty":"two"}`, `{"name":"a"}{"name":"b"}`, `nope`, `{"name":"` + strings.Repeat("x", MaxBody) + `"}`} {
		if status, out := answer(t, h, "POST", "/v1/orders", b); status != 400 || code(out) != CodeMalformed {
			t.Errorf("%.30q: %d %v", b, status, out)
		}
	}
}

func TestEveryErrorNamesItsRequest(t *testing.T) {
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { Write(w, r, NotFound()) }))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/v1/x", nil)
	req.Header.Set(RequestIDHeader, "abc-123")
	h.ServeHTTP(rec, req)
	if rec.Header().Get(RequestIDHeader) != "abc-123" || !strings.Contains(rec.Body.String(), `"request_id":"abc-123"`) {
		t.Errorf("the caller's id was not kept: %v %s", rec.Header(), rec.Body)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/v1/x", nil)
	req.Header.Set(RequestIDHeader, "<script>")
	h.ServeHTTP(rec, req)
	if id := rec.Header().Get(RequestIDHeader); id == "" || id == "<script>" {
		t.Errorf("a caller's id that is not a plain token was echoed: %q", id)
	}
}
