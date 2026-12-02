-- +goose Up
-- Liveness of each bookmark's URL, filled by the background link checker (LINK_CHECK_ENABLED), one row per
-- bookmark created on its first check. status is what the UI shows: 'ok' (reachable, or protected from bots) or
-- 'broken' (gone, or unreachable several checks in a row). http_status is the last response code (0 for a
-- network or DNS error), consecutive_failures counts temporary failures toward the broken threshold, and
-- broken_since is when the link first turned broken.
CREATE TABLE link_status (
    bookmark_id          TEXT NOT NULL PRIMARY KEY REFERENCES bookmarks (id) ON DELETE CASCADE,
    status               TEXT NOT NULL,
    http_status          INTEGER NOT NULL DEFAULT 0,
    consecutive_failures INTEGER NOT NULL DEFAULT 0,
    broken_since         TIMESTAMPTZ,
    checked_at           TIMESTAMPTZ NOT NULL
);
-- The checker picks the links whose check is longest ago; the index keeps that ordering cheap.
CREATE INDEX idx_link_status_checked ON link_status (checked_at);

-- +goose Down
DROP TABLE link_status;
