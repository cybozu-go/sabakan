package sabakan

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var versionFile string

// Version is sabakan version.
// It is read from the VERSION file at the repository root.
var Version = strings.TrimSpace(versionFile)

// SchemaVersion is the schema version
const SchemaVersion = "3"
