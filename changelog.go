// Package ragbag carries CHANGELOG.md into the binary: every instance shows the news of exactly its version
// (internal/changelog reads it, the app shows it as "What's new").
package ragbag

import _ "embed"

//go:embed CHANGELOG.md
var Changelog string
