// Package changelog reads CHANGELOG.md: one "## vX.Y.Z – YYYY-MM-DD" section per release, newest first, with
// notes for everybody and, below "### For self-hosters", notes for the people running an instance.
package changelog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Release is one version's section. Notes and Operators are Markdown, either may be empty (never both).
type Release struct {
	Version   string // "v1.2.3"
	Date      string // "2026-11-28"
	Notes     string
	Operators string
}

const (
	unreleased       = "Unreleased"
	operatorsHeading = "### For self-hosters"
)

// A hyphen is accepted for the dash, it is what keyboards have
var heading = regexp.MustCompile(`^(v\d+\.\d+\.\d+) [–-] (\d{4}-\d{2}-\d{2})$`)

// Parse returns the releases that have something to tell, in the order of the file. "## Unreleased" and what
// stands before the first section are left out; any other "## " heading must name a version and its day.
func Parse(source string) ([]Release, error) {
	var releases []Release
	var current *Release
	var notes, operators []string
	inOperators, skipping := false, true

	flush := func() {
		if current == nil {
			return
		}
		current.Notes = strings.TrimSpace(strings.Join(notes, "\n"))
		current.Operators = strings.TrimSpace(strings.Join(operators, "\n"))
		if current.Notes != "" || current.Operators != "" {
			releases = append(releases, *current)
		}
		current = nil
	}

	for number, line := range strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n") {
		if title, ok := strings.CutPrefix(line, "## "); ok {
			flush()
			notes, operators, inOperators = nil, nil, false
			title = strings.TrimSpace(title)
			if title == unreleased {
				skipping = true
				continue
			}
			match := heading.FindStringSubmatch(title)
			if match == nil {
				return nil, fmt.Errorf("line %d: %q is neither %q nor a version and its day like \"v1.2.3 – 2026-01-31\"", number+1, title, unreleased)
			}
			current, skipping = &Release{Version: match[1], Date: match[2]}, false
			continue
		}
		switch {
		case skipping:
		case strings.TrimSpace(line) == operatorsHeading:
			inOperators = true
		case inOperators:
			operators = append(operators, line)
		default:
			notes = append(notes, line)
		}
	}
	flush()
	return releases, nil
}

// Newer reports whether version a is a later release than b ("v0.10.0" is newer than "v0.9.2"). Anything that
// is not a version counts as older than every version.
func Newer(a, b string) bool {
	x, y := numbers(a), numbers(b)
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

func numbers(version string) [3]int {
	var result [3]int
	parts := strings.SplitN(strings.TrimPrefix(version, "v"), ".", 3)
	if len(parts) != 3 {
		return [3]int{-1, -1, -1}
	}
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil {
			return [3]int{-1, -1, -1}
		}
		result[i] = n
	}
	return result
}
