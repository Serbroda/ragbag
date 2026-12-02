package server

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/Serbroda/ragbag/internal/fetch"
	"github.com/Serbroda/ragbag/internal/store"
)

const (
	// linkStatusOK / linkStatusBroken are the values stored in link_status.status and sent to the frontend.
	linkStatusOK     = "ok"
	linkStatusBroken = "broken"
	// brokenThreshold is how many checks in a row a link must fail with a temporary-looking error (a timeout,
	// DNS, a 5xx) before it is shown as broken. A page that is outright gone (404/410) is shown broken at once.
	brokenThreshold = 3
	// linkCheckBatch is how many links one pass checks, linkCheckConcurrency how many at the same time.
	linkCheckBatch       = 50
	linkCheckConcurrency = 5
	// maxLinkCheckTick caps how often a pass runs; a shorter recheck interval runs the pass that often instead,
	// so a small LINK_CHECK_INTERVAL_MINUTES (while trying it out) actually takes effect.
	maxLinkCheckTick = 15 * time.Minute
)

// CheckLinks keeps every bookmark's URL liveness up to date (from main); it does nothing without
// LINK_CHECK_ENABLED. Each tick it takes a batch of the links whose check is due (never checked, or longer ago
// than LINK_CHECK_INTERVAL_HOURS), probes them with bounded concurrency and writes the result to link_status.
func (s *Server) CheckLinks(ctx context.Context) {
	if !s.cfg.LinkCheck.Enabled {
		return
	}
	slog.Info("checking links for dead ones", "recheck_minutes", s.cfg.LinkCheck.Interval.Minutes())
	// A minute after starting at the earliest: let the server come up first
	select {
	case <-ctx.Done():
		return
	case <-time.After(time.Minute):
	}
	tick := min(s.cfg.LinkCheck.Interval, maxLinkCheckTick)
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	for {
		if err := s.checkDueLinks(ctx); err != nil && ctx.Err() == nil {
			slog.Error("checking links failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Server) checkDueLinks(ctx context.Context) error {
	before := time.Now().Add(-s.cfg.LinkCheck.Interval)
	links, err := s.store.LinksDueForCheck(ctx, before, linkCheckBatch)
	if err != nil || len(links) == 0 {
		return err
	}
	slog.Debug("checking a batch of links", "count", len(links))
	sem := make(chan struct{}, linkCheckConcurrency)
	var wg sync.WaitGroup
	for _, link := range links {
		if ctx.Err() != nil {
			break
		}
		sem <- struct{}{}
		wg.Add(1)
		go func(link store.DueLink) {
			defer wg.Done()
			defer func() { <-sem }()
			s.checkOneLink(ctx, link)
		}(link)
	}
	wg.Wait()
	return nil
}

func (s *Server) checkOneLink(ctx context.Context, link store.DueLink) {
	result := s.fetch.Check(ctx, link.URL)
	status, failures, brokenSince := nextLinkStatus(result.Liveness, link.ConsecutiveFailures, link.BrokenSince, time.Now().UTC())
	if err := s.store.SaveLinkStatus(ctx, link.ID, status, result.StatusCode, failures, brokenSince, time.Now().UTC()); err != nil && ctx.Err() == nil {
		slog.Warn("saving link status failed", "bookmark", link.ID, "error", err)
		return
	}
	// A link turning broken is worth a line; staying broken or fine is not
	if status == linkStatusBroken && link.BrokenSince == nil {
		slog.Info("link looks broken", "bookmark", link.ID, "url", link.URL, "http_status", result.StatusCode)
	}
}

// nextLinkStatus decides a link's new status from the probe result and its history: reachable (or bot-protected)
// clears everything; a gone page (404/410) is broken at once; a temporary error only turns the link broken once
// it has failed brokenThreshold times running. brokenSince is kept from the first time it broke.
func nextLinkStatus(liveness fetch.Liveness, failures int, brokenSince *time.Time, now time.Time) (string, int, *time.Time) {
	switch liveness {
	case fetch.LiveUp, fetch.LiveProtected:
		return linkStatusOK, 0, nil
	default: // LiveGone, LiveError
		failures++
	}
	if liveness != fetch.LiveGone && failures < brokenThreshold {
		// A temporary-looking failure that has not reached the threshold yet: still shown as ok
		return linkStatusOK, failures, nil
	}
	if brokenSince == nil {
		brokenSince = &now
	}
	return linkStatusBroken, failures, brokenSince
}
