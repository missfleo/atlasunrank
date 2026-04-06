package atlasunrank

const headerMajor, headerMinor, headerPatch = 1, 0, 0

var (
	versionShort = "1.0"
	versionLong  = "$Version: atlasunrank 1.0 $"
)

// Version returns library version strings (VersionShort / VersionLong).
func Version(typ int) string {
	switch typ {
	case VersionShort:
		return versionShort
	case VersionLong:
		return versionLong
	default:
		return "not available"
	}
}
