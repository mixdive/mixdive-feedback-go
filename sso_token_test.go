package mixdivefeedback

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "s3cr3t"

// parse verifies a token the way the feedback portal does: HS256 only,
// against the shared secret, into a claims map.
func parse(t *testing.T, token, secret string) jwt.MapClaims {
	t.Helper()
	var claims jwt.MapClaims
	parser := jwt.NewParser(jwt.WithValidMethods([]string{"HS256"}))
	if _, err := parser.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) {
		return []byte(secret), nil
	}); err != nil {
		t.Fatalf("parse token: %v", err)
	}
	return claims
}

func TestCustomSSOTokenClaims(t *testing.T) {
	c := New("https://feedback.example.com", testSecret)

	token, err := c.CustomSSOToken("u9", "ada", "https://cdn.example.com/ada.png", time.Hour)
	if err != nil {
		t.Fatalf("CustomSSOToken: %v", err)
	}

	claims := parse(t, token, testSecret)
	for _, tc := range []struct{ key, want string }{
		{"userId", "u9"},
		{"sub", "u9"}, // the portal accepts either
		{"username", "ada"},
		{"photoUrl", "https://cdn.example.com/ada.png"},
		{"iss", "mixdive"},
	} {
		if got, _ := claims[tc.key].(string); got != tc.want {
			t.Errorf("claim %q = %q, want %q", tc.key, got, tc.want)
		}
	}

	exp, err := claims.GetExpirationTime()
	if err != nil || exp == nil {
		t.Fatalf("expiration: %v", err)
	}
	if d := time.Until(exp.Time); d < 55*time.Minute || d > time.Hour {
		t.Errorf("expires in %v, want ~1h", d)
	}
}

// A token signed with one secret must not verify under another — the whole
// trust model of the handoff rests on this.
func TestCustomSSOTokenRejectsWrongSecret(t *testing.T) {
	token, err := New("", testSecret).CustomSSOToken("u9", "", "", time.Hour)
	if err != nil {
		t.Fatalf("CustomSSOToken: %v", err)
	}

	parser := jwt.NewParser(jwt.WithValidMethods([]string{"HS256"}))
	if _, err := parser.Parse(token, func(*jwt.Token) (any, error) {
		return []byte("other-secret"), nil
	}); err == nil {
		t.Fatal("token verified under the wrong secret")
	}
}

// An already-expired ttl must produce a token the portal rejects, rather
// than one that quietly lives forever.
func TestCustomSSOTokenExpired(t *testing.T) {
	token, err := New("", testSecret).CustomSSOToken("u9", "", "", -time.Minute)
	if err != nil {
		t.Fatalf("CustomSSOToken: %v", err)
	}

	parser := jwt.NewParser(jwt.WithValidMethods([]string{"HS256"}))
	if _, err := parser.Parse(token, func(*jwt.Token) (any, error) {
		return []byte(testSecret), nil
	}); err == nil {
		t.Fatal("expired token verified")
	}
}

// Optional claims stay in the payload as empty strings rather than being
// omitted, which is what the portal's "did they send a username?" check
// reads.
func TestCustomSSOTokenOptionalFieldsEmpty(t *testing.T) {
	token, err := New("", testSecret).CustomSSOToken("u9", "", "", time.Hour)
	if err != nil {
		t.Fatalf("CustomSSOToken: %v", err)
	}

	claims := parse(t, token, testSecret)
	for _, key := range []string{"username", "photoUrl"} {
		got, ok := claims[key]
		if !ok {
			t.Errorf("claim %q missing", key)
			continue
		}
		if s, _ := got.(string); s != "" {
			t.Errorf("claim %q = %q, want empty", key, s)
		}
	}
}

func TestNewTrimsTrailingSlash(t *testing.T) {
	if got := New("https://feedback.example.com/", testSecret).serverUrl; got != "https://feedback.example.com" {
		t.Errorf("serverUrl = %q, want trailing slash trimmed", got)
	}
}
