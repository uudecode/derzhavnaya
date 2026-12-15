package talks

import (
	"strings"
	"testing"
	"time"
)

func TestFormTokens(t *testing.T) {
	now := time.Unix(1800000000, 0)
	f := NewFormTokenSigner([]byte(strings.Repeat("a", 32)))
	token := f.Issue("browser-a", "request-a", now)
	for _, tc := range []struct {
		name, token, sender, request string
		age                          time.Duration
		valid                        bool
	}{
		{"normal", token, "browser-a", "request-a", 4 * time.Second, true},
		{"instant", token, "browser-a", "request-a", 0, false},
		{"expired", token, "browser-a", "request-a", 24*time.Hour + time.Second, false},
		{"future", token, "browser-a", "request-a", -time.Minute, false},
		{"another browser", token, "browser-b", "request-a", 4 * time.Second, false},
		{"another request", token, "browser-a", "request-b", 4 * time.Second, false},
		{"tampered time", "1700000000" + token[10:], "browser-a", "request-a", 4 * time.Second, false},
		{"tampered mac", token[:len(token)-2] + "zz", "browser-a", "request-a", 4 * time.Second, false},
		{"missing", "", "browser-a", "request-a", 4 * time.Second, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if f.Valid(tc.token, tc.sender, tc.request, now.Add(tc.age)) != tc.valid {
				t.Fatal("wrong token decision")
			}
		})
	}
	replica := NewFormTokenSigner([]byte(strings.Repeat("a", 32)))
	if !replica.Valid(token, "browser-a", "request-a", now.Add(time.Minute)) {
		t.Fatal("replica rejected token")
	}
	if NewFormTokenSigner(nil).Valid(token, "browser-a", "request-a", now.Add(time.Minute)) {
		t.Fatal("empty key accepted")
	}
}
