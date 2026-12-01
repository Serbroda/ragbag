package server

import (
	"bytes"
	"log/slog"
	"net/http"
	"sync"

	ragbag "github.com/Serbroda/ragbag"
	"github.com/Serbroda/ragbag/internal/api"
	"github.com/Serbroda/ragbag/internal/changelog"
	"github.com/labstack/echo/v4"
)

// What's new: CHANGELOG.md is built into the binary, so every instance tells the news of exactly its version.
// It is the same for everybody and public; the notes for operators are no secret either (the file is in the
// repository), the frontend just shows them to instance admins only. Who has seen what is kept in the browser.

// releaseNotes are the releases with their Markdown rendered, newest first. A file that cannot be read gives
// none (a test keeps that from being released).
var releaseNotes = sync.OnceValue(func() []api.ReleaseNotesDto {
	releases, err := changelog.Parse(ragbag.Changelog)
	if err != nil {
		slog.Error("the changelog cannot be read", "error", err)
		return []api.ReleaseNotesDto{}
	}
	notes := make([]api.ReleaseNotesDto, 0, len(releases))
	for _, release := range releases {
		dto := api.ReleaseNotesDto{Version: release.Version, Date: release.Date, Html: renderNotes(release.Notes)}
		if release.Operators != "" {
			html := renderNotes(release.Operators)
			dto.OperatorsHtml = &html
		}
		notes = append(notes, dto)
	}
	return notes
})

func renderNotes(source string) string {
	var html bytes.Buffer
	if err := markdown.Convert([]byte(source), &html); err != nil {
		slog.Error("the changelog cannot be rendered", "error", err)
		return ""
	}
	return html.String()
}

// latestNews is the newest version with news for everybody, "" without any. Releases that only have notes for
// operators do not count: most people would be told about news they cannot see.
func latestNews() string {
	for _, release := range releaseNotes() {
		if release.Html != "" {
			return release.Version
		}
	}
	return ""
}

func (s *Server) GetChangelog(c echo.Context) error {
	return c.JSON(http.StatusOK, api.ChangelogDto{Releases: releaseNotes()})
}
