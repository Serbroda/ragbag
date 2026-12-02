package server

import (
	"testing"
	"time"

	"github.com/Serbroda/ragbag/internal/fetch"
)

func TestNextLinkStatus(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	earlier := now.Add(-48 * time.Hour)

	t.Run("reachable clears everything", func(t *testing.T) {
		status, failures, since := nextLinkStatus(fetch.LiveUp, 2, &earlier, now)
		if status != linkStatusOK || failures != 0 || since != nil {
			t.Fatalf("got %s, %d, %v", status, failures, since)
		}
	})

	t.Run("bot-protected is treated as reachable", func(t *testing.T) {
		status, failures, since := nextLinkStatus(fetch.LiveProtected, 5, &earlier, now)
		if status != linkStatusOK || failures != 0 || since != nil {
			t.Fatalf("got %s, %d, %v", status, failures, since)
		}
	})

	t.Run("gone is broken at once", func(t *testing.T) {
		status, failures, since := nextLinkStatus(fetch.LiveGone, 0, nil, now)
		if status != linkStatusBroken || failures != 1 || since == nil || !since.Equal(now) {
			t.Fatalf("got %s, %d, %v", status, failures, since)
		}
	})

	t.Run("a single temporary error is not broken yet", func(t *testing.T) {
		status, failures, since := nextLinkStatus(fetch.LiveError, 0, nil, now)
		if status != linkStatusOK || failures != 1 || since != nil {
			t.Fatalf("got %s, %d, %v", status, failures, since)
		}
	})

	t.Run("temporary errors turn broken at the threshold", func(t *testing.T) {
		status, failures, since := nextLinkStatus(fetch.LiveError, brokenThreshold-1, nil, now)
		if status != linkStatusBroken || failures != brokenThreshold || since == nil || !since.Equal(now) {
			t.Fatalf("got %s, %d, %v", status, failures, since)
		}
	})

	t.Run("broken_since is kept from the first break", func(t *testing.T) {
		status, _, since := nextLinkStatus(fetch.LiveGone, brokenThreshold, &earlier, now)
		if status != linkStatusBroken || since == nil || !since.Equal(earlier) {
			t.Fatalf("got %s, %v (wanted broken, kept %v)", status, since, earlier)
		}
	})
}
