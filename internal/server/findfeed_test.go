package server_test

import (
	"testing"
)

func TestFindBookmarkFeed(t *testing.T) {
	e := newEnv(t)
	owner := e.register()
	space := e.firstSpace(owner)
	collection := e.createCollection(owner, space, "Links", "")

	// A loopback URL is refused by the SSRF guard, so no feed is found: found=false, not an error
	e.req("POST", "/api/v1/collections/%s/bookmarks/feed", collection).as(owner).
		json(`{"url":"http://127.0.0.1/blog"}`).expect(200).has("found", false)

	// An address that is not a URL is a 400
	e.req("POST", "/api/v1/collections/%s/bookmarks/feed", collection).as(owner).
		json(`{"url":"not a url"}`).expect(400)

	// A viewer may not add or edit links, so the lookup is closed to them
	viewer := e.register()
	e.join(viewer, space, "VIEWER", owner)
	e.req("POST", "/api/v1/collections/%s/bookmarks/feed", collection).as(viewer).
		json(`{"url":"http://127.0.0.1/blog"}`).expect(403)
}
