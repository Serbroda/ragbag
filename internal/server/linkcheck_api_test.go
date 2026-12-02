package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/Serbroda/ragbag/internal/store"
	"github.com/stretchr/testify/require"
)

func TestLinkStatusStoreRoundTrip(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	owner := e.register()
	space := e.firstSpace(owner)
	collection := e.createCollection(owner, space, "Links", "")
	bookmark := e.createBookmark(owner, collection)

	// A never-checked link is due; nothing is broken yet
	due, err := e.store.LinksDueForCheck(ctx, time.Now(), 50)
	require.NoError(t, err)
	require.Contains(t, dueIDs(due), bookmark, "a never-checked link must be due")

	broken, err := e.store.BrokenLinks(ctx, space, nil, 50)
	require.NoError(t, err)
	require.Empty(t, broken)

	// Mark it broken, as the checker would
	since := time.Now().Add(-72 * time.Hour)
	require.NoError(t, e.store.SaveLinkStatus(ctx, bookmark, "broken", 404, 3, &since, time.Now()))

	// Now it is no longer due (checked just now) but shows up as broken
	due, err = e.store.LinksDueForCheck(ctx, time.Now().Add(-time.Hour), 50)
	require.NoError(t, err)
	require.NotContains(t, dueIDs(due), bookmark, "a just-checked link is not due again")

	broken, err = e.store.BrokenLinks(ctx, space, nil, 50)
	require.NoError(t, err)
	require.Len(t, broken, 1)
	require.Equal(t, bookmark, broken[0].ID)
	require.Equal(t, 404, broken[0].HTTPStatus)

	// Excluding the collection (hidden for the member) drops it
	broken, err = e.store.BrokenLinks(ctx, space, []string{collection}, 50)
	require.NoError(t, err)
	require.Empty(t, broken)
}

func TestBrokenLinkSurfacesOnCardAndBell(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	owner := e.register()
	space := e.firstSpace(owner)
	collection := e.createCollection(owner, space, "Links", "")
	bookmark := e.createBookmark(owner, collection)

	since := time.Now().Add(-48 * time.Hour)
	require.NoError(t, e.store.SaveLinkStatus(ctx, bookmark, "broken", 410, 1, &since, time.Now()))

	// The card carries the broken status
	res := e.req("GET", "/api/v1/collections/%s/bookmarks", collection).as(owner).expect(200)
	res.has("0.linkStatus", "broken").has("0.linkHttpStatus", 410)
	require.True(t, res.get("0.linkBrokenSince").Exists(), "a broken link reports since when it broke")

	// The owner may fix links, so the bell lists it
	bell := e.req("GET", "/api/v1/spaces/%s/broken-links", space).as(owner).expect(200)
	bell.has("#", 1).has("0.id", bookmark).has("0.httpStatus", 410)

	// A viewer cannot fix links, so the bell is closed to them
	viewer := e.register()
	e.join(viewer, space, "VIEWER", owner)
	e.req("GET", "/api/v1/spaces/%s/broken-links", space).as(viewer).expect(403)
}

func TestReachableLinkHasNoStatus(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	owner := e.register()
	space := e.firstSpace(owner)
	collection := e.createCollection(owner, space, "Links", "")
	bookmark := e.createBookmark(owner, collection)

	// A link checked and found fine carries no mark to the frontend
	require.NoError(t, e.store.SaveLinkStatus(ctx, bookmark, "ok", 200, 0, nil, time.Now()))
	res := e.req("GET", "/api/v1/collections/%s/bookmarks", collection).as(owner).expect(200)
	require.False(t, res.get("0.linkStatus").Exists(), "a reachable link sends no status")
	e.req("GET", "/api/v1/spaces/%s/broken-links", space).as(owner).expect(200).has("#", 0)
}

func dueIDs(due []store.DueLink) []string {
	ids := make([]string, len(due))
	for i, d := range due {
		ids[i] = d.ID
	}
	return ids
}
