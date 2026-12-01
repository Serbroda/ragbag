package server_test

import (
	"testing"

	ragbag "github.com/Serbroda/ragbag"
	"github.com/Serbroda/ragbag/internal/changelog"
	"github.com/stretchr/testify/require"
)

func TestChangelog(t *testing.T) {
	e := newEnv(t)
	releases, err := changelog.Parse(ragbag.Changelog)
	require.NoError(t, err)

	// Public like the feature flags, which name the newest release with news for everybody
	list := e.req("GET", "/api/app/changelog").expect(200)
	require.Len(t, list.get("releases").Array(), len(releases))
	latest := ""
	for i, release := range list.get("releases").Array() {
		require.Equal(t, releases[i].Version, release.Get("version").String())
		require.Equal(t, releases[i].Date, release.Get("date").String())
		html := release.Get("html").String()
		require.Equal(t, releases[i].Notes == "", html == "", release.Get("version").String())
		require.Equal(t, releases[i].Operators != "", release.Get("operatorsHtml").Exists(), release.Get("version").String())
		require.NotContains(t, html, "**", "rendered, not Markdown")
		if latest == "" && html != "" {
			latest = release.Get("version").String()
		}
	}
	require.NotEmpty(t, latest)
	e.req("GET", "/api/app/config/features").expect(200).has("changelog", latest)
}
