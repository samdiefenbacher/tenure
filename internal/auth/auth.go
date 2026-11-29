// Package auth is single-user password auth with an HMAC-signed session cookie.
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const cookieName = "lms_session"
const ttl = 30 * 24 * time.Hour

type Auth struct {
	password string
	secret   []byte
	secure   bool
}

func New(password, secret string, secure bool) *Auth {
	if secret == "" {
		// Derive a stable secret from the password so sessions survive restarts.
		// "sams-lms" is the project's original name, kept so existing sessions stay valid.
		sum := sha256.Sum256([]byte("sams-lms:" + password))
		secret = string(sum[:])
	}
	return &Auth{password: password, secret: []byte(secret), secure: secure}
}

func (a *Auth) Enabled() bool { return a.password != "" }

func (a *Auth) CheckPassword(p string) bool {
	return subtle.ConstantTimeCompare([]byte(p), []byte(a.password)) == 1
}

func (a *Auth) sign(payload string) string {
	m := hmac.New(sha256.New, a.secret)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (a *Auth) SetSession(w http.ResponseWriter) {
	exp := strconv.FormatInt(time.Now().Add(ttl).Unix(), 10)
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: exp + "." + a.sign(exp), Path: "/",
		HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode, MaxAge: int(ttl.Seconds()),
	})
}

func (a *Auth) Clear(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
}

// Locked means production with no password configured: refuse everything rather than run open.
func (a *Auth) Locked() bool { return !a.Enabled() && a.secure }

func (a *Auth) Valid(r *http.Request) bool {
	if a.Locked() {
		return false
	}
	if !a.Enabled() {
		return true
	}
	c, err := r.Cookie(cookieName)
	if err != nil {
		return false
	}
	exp, sig, ok := strings.Cut(c.Value, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(a.sign(exp))) {
		return false
	}
	n, err := strconv.ParseInt(exp, 10, 64)
	return err == nil && time.Now().Unix() < n
}

func (a *Auth) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.Valid(r) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"error":"unauthorized"}`)
			return
		}
		next.ServeHTTP(w, r)
	})
}
