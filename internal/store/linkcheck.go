package store

import (
	"context"
	"time"
)

// DueLink is a bookmark whose URL the checker is about to probe, with the previous result it needs to decide
// whether a new failure makes the link broken.
type DueLink struct {
	ID                  string     `db:"id"`
	URL                 string     `db:"url"`
	ConsecutiveFailures int        `db:"consecutive_failures"`
	BrokenSince         *time.Time `db:"broken_since"`
}

// LinksDueForCheck returns up to limit http(s) links whose liveness was never checked or last checked before
// `before`, never-checked first and otherwise the longest ago, so every link is revisited in turn. Trashed
// links are left out.
func (s *Store) LinksDueForCheck(ctx context.Context, before time.Time, limit int) ([]DueLink, error) {
	var links []DueLink
	err := s.sel(ctx, &links, `SELECT b.id, b.url, COALESCE(ls.consecutive_failures, 0) AS consecutive_failures,
		ls.broken_since
		FROM bookmarks b LEFT JOIN link_status ls ON ls.bookmark_id = b.id
		WHERE b.deleted_at IS NULL AND (b.url LIKE 'http://%' OR b.url LIKE 'https://%')
		AND (ls.checked_at IS NULL OR ls.checked_at < ?)
		ORDER BY CASE WHEN ls.checked_at IS NULL THEN 0 ELSE 1 END, ls.checked_at
		LIMIT ?`, before.UTC(), limit)
	return links, err
}

// SaveLinkStatus writes (or replaces) the latest check result of a link.
func (s *Store) SaveLinkStatus(ctx context.Context, bookmarkID, status string, httpStatus, consecutiveFailures int,
	brokenSince *time.Time, checkedAt time.Time) error {
	var since any
	if brokenSince != nil {
		since = brokenSince.UTC()
	}
	_, err := s.exec(ctx, `INSERT INTO link_status
		(bookmark_id, status, http_status, consecutive_failures, broken_since, checked_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (bookmark_id) DO UPDATE SET status = excluded.status, http_status = excluded.http_status,
		consecutive_failures = excluded.consecutive_failures, broken_since = excluded.broken_since,
		checked_at = excluded.checked_at`,
		bookmarkID, status, httpStatus, consecutiveFailures, since, checkedAt.UTC())
	return err
}

// BrokenLink is a link the checker found broken, for the news bell of members who may fix it.
type BrokenLink struct {
	ID           string    `db:"id"`
	CollectionID string    `db:"collection_id"`
	URL          string    `db:"url"`
	Title        *string   `db:"title"`
	HTTPStatus   int       `db:"http_status"`
	BrokenSince  time.Time `db:"broken_since"`
}

// BrokenLinks lists the space's broken links outside the hidden collections, the most recently broken first.
func (s *Store) BrokenLinks(ctx context.Context, spaceID string, hidden []string, limit int) ([]BrokenLink, error) {
	query, args := excludeCollections(`SELECT b.id, b.collection_id, b.url, b.title, ls.http_status, ls.broken_since
		FROM bookmarks b JOIN collections c ON c.id = b.collection_id AND b.deleted_at IS NULL
		JOIN link_status ls ON ls.bookmark_id = b.id
		WHERE c.space_id = ? AND ls.status = 'broken'`, []any{spaceID}, hidden)
	var links []BrokenLink
	err := s.selIn(ctx, &links, query+` ORDER BY ls.broken_since DESC, b.id LIMIT ?`, append(args, limit)...)
	return links, err
}
