package atlasunrank

import (
	"fmt"
	"io"
	"math/big"
	"os"
	"strings"
)

// Print writes one combination to stdout.
func Print(config *Config, seq uint64, nitems uint32, items []string) int {
	return Fprint(os.Stdout, config, seq, nitems, items)
}

// Fprint prints one combination to w.
func Fprint(w io.Writer, config *Config, seq uint64, nitems uint32, items []string) int {
	delimiter := " "
	prefix := ""
	suffix := ""
	nul := false
	showNumbers := false
	if config != nil {
		if config.Delimiter != "" {
			delimiter = config.Delimiter
		}
		prefix = config.Prefix
		suffix = config.Suffix
		if (config.Options & OptNulPrint) != 0 {
			nul = true
		}
		if (config.Options & OptNumbers) != 0 {
			showNumbers = true
		}
	}
	var b strings.Builder
	if showNumbers {
		fmt.Fprintf(&b, "%d ", seq)
	}
	b.WriteString(prefix)
	for n := uint32(0); n < nitems; n++ {
		b.WriteString(items[n])
		if n+1 < nitems {
			b.WriteString(delimiter)
		}
	}
	b.WriteString(suffix)
	if nul {
		b.WriteByte(0)
	} else {
		b.WriteByte('\n')
	}
	_, _ = w.Write([]byte(b.String()))
	return 0
}

// PrintBN is the arbitrary-precision printer.
func PrintBN(config *Config, seq *big.Int, nitems uint32, items []string) int {
	return FprintBN(os.Stdout, config, seq, nitems, items)
}

// FprintBN prints one combination with arbitrary-precision sequence number.
func FprintBN(w io.Writer, config *Config, seq *big.Int, nitems uint32, items []string) int {
	delimiter := " "
	prefix := ""
	suffix := ""
	nul := false
	showNumbers := false
	if config != nil {
		if config.Delimiter != "" {
			delimiter = config.Delimiter
		}
		prefix = config.Prefix
		suffix = config.Suffix
		if (config.Options & OptNulPrint) != 0 {
			nul = true
		}
		if (config.Options & OptNumbers) != 0 {
			showNumbers = true
		}
	}
	var b strings.Builder
	if showNumbers {
		b.WriteString(seq.String())
		b.WriteByte(' ')
	}
	b.WriteString(prefix)
	for n := uint32(0); n < nitems; n++ {
		b.WriteString(items[n])
		if n+1 < nitems {
			b.WriteString(delimiter)
		}
	}
	b.WriteString(suffix)
	if nul {
		b.WriteByte(0)
	} else {
		b.WriteByte('\n')
	}
	_, _ = w.Write([]byte(b.String()))
	return 0
}
