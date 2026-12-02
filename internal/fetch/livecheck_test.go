package fetch

import (
	"context"
	"errors"
	"testing"
)

func TestClassifyLiveness(t *testing.T) {
	cases := []struct {
		name string
		code int
		err  error
		want Liveness
	}{
		{"ok", 200, nil, LiveUp},
		{"redirect counts as reachable", 301, nil, LiveUp},
		{"not found is gone", 404, nil, LiveGone},
		{"gone is gone", 410, nil, LiveGone},
		{"unauthorized is protected", 401, nil, LiveProtected},
		{"forbidden is protected", 403, nil, LiveProtected},
		{"rate limited is protected", 429, nil, LiveProtected},
		{"server error is a temporary error", 500, nil, LiveError},
		{"bad request is a temporary error", 400, nil, LiveError},
		{"transport error wins over any code", 0, errors.New("timeout"), LiveError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := classify(tc.code, tc.err); got != tc.want {
				t.Errorf("classify(%d, %v) = %d, want %d", tc.code, tc.err, got, tc.want)
			}
		})
	}
}

// Check refuses the same addresses as Get (SSRF guard) and reports them as an error, never as a gone page.
func TestCheckRefusesUnreachable(t *testing.T) {
	client := NewClient(false)
	for _, target := range []string{
		"http://127.0.0.1/", "http://192.168.1.1/", "http://does-not-exist.invalid/", "ftp://example.org/", "notaurl",
	} {
		if got := client.Check(context.Background(), target); got.Liveness != LiveError {
			t.Errorf("%s: liveness = %d, want LiveError", target, got.Liveness)
		}
	}
}
