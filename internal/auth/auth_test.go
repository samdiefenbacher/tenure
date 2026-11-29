package auth

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func sessionCookie(t *testing.T, a *Auth) *http.Cookie {
	t.Helper()
	rec := httptest.NewRecorder()
	a.SetSession(rec)
	for _, c := range rec.Result().Cookies() {
		if c.Name == cookieName {
			return c
		}
	}
	t.Fatal("no session cookie set")
	return nil
}

func reqWith(c *http.Cookie) *http.Request {
	r := httptest.NewRequest("GET", "/api/courses", nil)
	if c != nil {
		r.AddCookie(c)
	}
	return r
}

func TestPassword(t *testing.T) {
	a := New("correct horse", "", true)
	if !a.CheckPassword("correct horse") || a.CheckPassword("wrong") || a.CheckPassword("") {
		t.Fatal("password check is wrong")
	}
}

func TestSessionCookie(t *testing.T) {
	a := New("pw", "", true)
	c := sessionCookie(t, a)
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie flags: %+v", c)
	}
	if !a.Valid(reqWith(c)) {
		t.Fatal("fresh session rejected")
	}
	if a.Valid(reqWith(nil)) {
		t.Fatal("request without a cookie accepted")
	}

	// A tampered signature or a forged expiry is rejected.
	exp, sig, _ := strings.Cut(c.Value, ".")
	if a.Valid(reqWith(&http.Cookie{Name: cookieName, Value: exp + "." + sig + "x"})) {
		t.Fatal("tampered signature accepted")
	}
	later := strconv.FormatInt(time.Now().Add(1000*time.Hour).Unix(), 10)
	if a.Valid(reqWith(&http.Cookie{Name: cookieName, Value: later + "." + sig})) {
		t.Fatal("forged expiry accepted")
	}

	// An expired but correctly signed session is rejected.
	old := strconv.FormatInt(time.Now().Add(-time.Hour).Unix(), 10)
	if a.Valid(reqWith(&http.Cookie{Name: cookieName, Value: old + "." + a.sign(old)})) {
		t.Fatal("expired session accepted")
	}

	// Changing the password invalidates existing sessions.
	if New("new pw", "", true).Valid(reqWith(c)) {
		t.Fatal("session survived a password change")
	}
}

func TestLockedInProductionWithoutPassword(t *testing.T) {
	prod := New("", "", true)
	if !prod.Locked() || prod.Valid(reqWith(nil)) {
		t.Fatal("production without a password must be locked")
	}
	local := New("", "", false)
	if local.Locked() || !local.Valid(reqWith(nil)) {
		t.Fatal("local dev without a password should be open")
	}
}

func TestMiddleware(t *testing.T) {
	a := New("pw", "", false)
	h := a.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqWith(nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated request: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqWith(sessionCookie(t, a)))
	if rec.Code != 204 {
		t.Fatalf("authenticated request: %d", rec.Code)
	}
}
