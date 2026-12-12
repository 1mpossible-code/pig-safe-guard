package safe_guard

import (
	"testing"
	"time"
)

func TestDangerPolicy(t *testing.T) {
	now := time.Now()
	mode := dangerMode{mode: "partial", until: now.Add(time.Hour), cwd: "/repo", allow: map[string]bool{"rm -f build/artifact": true}}
	if !mode.allows("/repo", "rm -f build/artifact", false) || mode.allows("/other", "rm -f build/artifact", false) || mode.allows("/repo", "rm -f build/artifact", true) || mode.allows("/repo", "rm -f other", false) {
		t.Fatal("partial must only allow the exact unprotected command in its checkout")
	}
	mode.mode = "full"
	if !mode.allows("/other", "", true) {
		t.Fatal("full should skip Safe Guard approval")
	}
	if mode.expire(now) || !mode.expire(now.Add(time.Hour)) || mode.allows("/repo", "rm -f build/artifact", false) || mode.allow != nil {
		t.Fatal("expiry must restore the default policy and discard the allowlist")
	}
}

func TestDangerDuration(t *testing.T) {
	for input, want := range map[string]bool{"": false, "0s": false, "59s": false, "1m": true, "8h": true, "24h": true, "25h": false} {
		if _, err := parseDangerDuration(input); (err == nil) != want {
			t.Errorf("duration %q: %v, want valid=%v", input, err, want)
		}
	}
}
