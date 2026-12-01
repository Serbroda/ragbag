package changelog_test

import (
	"testing"
	"time"

	ragbag "github.com/Serbroda/ragbag"
	"github.com/Serbroda/ragbag/internal/changelog"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	releases, err := changelog.Parse(`# Changelog

Introduction, not part of any release.

## Unreleased

- **Not out yet:** stays hidden.

## v1.2.0 – 2026-03-01

- **Something new:** for everybody.

### Details

More for everybody.

### For self-hosters

- ` + "`NEW_SETTING`" + ` turns it on.

## v1.1.1 - 2026-02-20

### For self-hosters

- Only for operators.

## v1.1.0 – 2026-02-01

## v1.0.0 – 2026-01-01

- The first one.
`)
	require.NoError(t, err)
	require.Len(t, releases, 3, "the unreleased and the empty section are left out")

	require.Equal(t, "v1.2.0", releases[0].Version)
	require.Equal(t, "2026-03-01", releases[0].Date)
	require.Equal(t, "- **Something new:** for everybody.\n\n### Details\n\nMore for everybody.", releases[0].Notes)
	require.Equal(t, "- `NEW_SETTING` turns it on.", releases[0].Operators)

	require.Equal(t, "v1.1.1", releases[1].Version, "a hyphen works as the dash")
	require.Empty(t, releases[1].Notes)
	require.Equal(t, "- Only for operators.", releases[1].Operators)

	require.Equal(t, "- The first one.", releases[2].Notes)

	_, err = changelog.Parse("## Version 2\n\n- typo in the heading\n")
	require.ErrorContains(t, err, "line 1")
}

func TestNewer(t *testing.T) {
	require.True(t, changelog.Newer("v0.10.0", "v0.9.2"))
	require.True(t, changelog.Newer("v1.0.0", "v0.99.99"))
	require.False(t, changelog.Newer("v0.9.2", "v0.9.2"))
	require.False(t, changelog.Newer("v0.9.2", "v0.10.0"))
	require.True(t, changelog.Newer("v0.1.0", ""), "no version is older than any version")
	require.False(t, changelog.Newer("dev", "v0.1.0"))
}

// The file every build embeds: a typo in a heading would otherwise only show as a missing entry in the app.
func TestChangelogFile(t *testing.T) {
	releases, err := changelog.Parse(ragbag.Changelog)
	require.NoError(t, err)
	require.NotEmpty(t, releases)
	for i, release := range releases {
		_, err := time.Parse(time.DateOnly, release.Date)
		require.NoError(t, err, release.Version)
		if i > 0 {
			require.True(t, changelog.Newer(releases[i-1].Version, release.Version), "%s stands above %s", releases[i-1].Version, release.Version)
			require.GreaterOrEqual(t, releases[i-1].Date, release.Date, release.Version)
		}
	}
}
