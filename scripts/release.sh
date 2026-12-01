#!/bin/sh
# Tags the next version on main: scripts/release.sh patch|minor|major (or make release-patch etc.).
# Git tags are the only place the version lives; builds take it from `git describe`. Pushing stays a
# separate step, the script prints the command. Entries below "## Unreleased" in CHANGELOG.md are filed under
# the new version first.
set -eu

part=${1:-}
case "$part" in
patch | minor | major) ;;
*)
	echo "Usage: $0 patch|minor|major" >&2
	exit 2
	;;
esac

if [ "$(git rev-parse --abbrev-ref HEAD)" != main ]; then
	echo "Releases are tagged on main" >&2
	exit 1
fi
if [ -n "$(git status --porcelain)" ]; then
	echo "Commit or stash your changes first" >&2
	exit 1
fi

current=$(git describe --tags --abbrev=0 --match 'v[0-9]*.[0-9]*.[0-9]*' 2>/dev/null || echo v0.0.0)
if [ "$current" != v0.0.0 ] && [ "$(git rev-list -n 1 "$current")" = "$(git rev-parse HEAD)" ]; then
	echo "This commit is already $current" >&2
	exit 1
fi

# shellcheck disable=SC2046 # split "1.2.3" into its parts
set -- $(echo "${current#v}" | tr . ' ')
case "$part" in
major) next="v$(($1 + 1)).0.0" ;;
minor) next="v$1.$(($2 + 1)).0" ;;
patch) next="v$1.$2.$(($3 + 1))" ;;
esac

# What's new: entries waiting below "## Unreleased" in CHANGELOG.md become the section of this version, in a
# commit of its own that gets the tag. Without entries the file stays as it is (a release with nothing to tell).
if awk '/^## /{inside = ($0 == "## Unreleased"); next} inside && NF {found = 1} END {exit !found}' CHANGELOG.md; then
	awk -v heading="## $next – $(date +%Y-%m-%d)" \
		'$0 == "## Unreleased" {print; print ""; print heading; next} {print}' CHANGELOG.md >CHANGELOG.md.new
	mv CHANGELOG.md.new CHANGELOG.md
	git commit -q -m "Changelog for $next" CHANGELOG.md
	echo "CHANGELOG.md: the unreleased entries are $next now"
fi

git tag -a "$next" -m "ragbag $next"
echo "Tagged $next (was $current). Publish it with: git push origin main $next"
