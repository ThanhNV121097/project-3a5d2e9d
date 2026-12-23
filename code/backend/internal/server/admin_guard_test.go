package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/db"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/password"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/migrations"
)

// TestTheManagementWritesAnswerAsTheAdminGuardSays wires the real handler: a
// generic write of the data module is 401 with no session, 403 with an
// organizer's, and goes through with the admin's.
func TestTheManagementWritesAnswerAsTheAdminGuardSays(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("server_%d", time.Now().UnixNano())
	root, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(root.Close)
	if _, err := root.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = root.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE") })
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	hash, err := password.Hash("right-password")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range [][2]string{{"boss@example.com", "admin"}, {"lan@example.com", "organizer"}} {
		if _, err := pool.Exec(ctx, `INSERT INTO accounts (email, name, password_hash, role) VALUES ($1, 'X', $2, $3)`, a[0], hash, a[1]); err != nil {
			t.Fatal(err)
		}
	}
	h := Handler(pool.Ping, pool)
	send := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	signIn := func(path, email, name string) *http.Cookie {
		rec := send("POST", path, fmt.Sprintf(`{"email":%q,"password":"right-password"}`, email), nil)
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
		for _, c := range rec.Result().Cookies() {
			if c.Name == name {
				return c
			}
		}
		t.Fatalf("%s set no %s cookie", path, name)
		return nil
	}
	admin := signIn("/v1/admin/sessions", "boss@example.com", "chot_admin_session")
	organizer := signIn("/v1/sessions", "lan@example.com", "chot_session")
	venue := `{"name":"Góc Phố","area":"District 2","kind":"Street stall","tagline":"A corner","good_for":["Quick stops"],"group_max":6,"seats":12}`
	count := func() int {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM venues`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	before := count()
	if rec := send("POST", "/v1/venues", venue, nil); rec.Code != 401 || !strings.Contains(rec.Body.String(), "UNAUTHENTICATED") {
		t.Fatalf("no session: %d %s", rec.Code, rec.Body)
	}
	if rec := send("POST", "/v1/venues", venue, organizer); rec.Code != 403 || !strings.Contains(rec.Body.String(), "PERMISSION_DENIED") {
		t.Fatalf("organizer: %d %s", rec.Code, rec.Body)
	}
	if count() != before {
		t.Fatal("a refused write created a venue")
	}
	if rec := send("POST", "/v1/venues", venue, admin); rec.Code != 201 {
		t.Fatalf("admin: %d %s", rec.Code, rec.Body)
	}
	if count() != before+1 {
		t.Fatal("the admin's write did not create a venue")
	}
	// The overview answers the same three.
	if rec := send("GET", "/v1/admin/overview", "", nil); rec.Code != 401 {
		t.Fatalf("overview, no session: %d", rec.Code)
	}
	if rec := send("GET", "/v1/admin/overview", "", organizer); rec.Code != 403 {
		t.Fatalf("overview, organizer: %d", rec.Code)
	}
	if rec := send("GET", "/v1/admin/overview", "", admin); rec.Code != 200 {
		t.Fatalf("overview, admin: %d", rec.Code)
	}
}
