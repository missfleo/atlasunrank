// Package atlasunrank implements lexicographic combination enumeration, counts,
// and unranking (including arbitrary-precision paths).
package atlasunrank

import "math/big"

// Option bits for Config.Options.
const (
	OptDebug   = 0x01
	OptNulParse = 0x02
	OptNulPrint = 0x04
	OptEmpty   = 0x08
	OptNumbers = 0x10
)

// Version type for Version().
const (
	VersionShort = 0
	VersionLong  = 1
)

// Config holds enumeration options, sizes, delimiters, and optional BN fields.
type Config struct {
	Options   uint8
	Delimiter string
	Prefix    string
	Suffix    string
	SizeMin   uint32
	SizeMax   uint32
	Count     uint64
	Start     uint64
	Data      any

	Action func(cfg *Config, seq uint64, nitems uint32, items []string) int

	CountBN *big.Int
	StartBN *big.Int
	ActionBN func(cfg *Config, seq *big.Int, nitems uint32, items []string) int
}

// XItem holds transform operands when using -X (reserved for future use).
type XItem struct {
	CP string
	LD float64
}

// BuildInfo reports library build metadata.
var BuildInfo struct {
	Debug bool
}
