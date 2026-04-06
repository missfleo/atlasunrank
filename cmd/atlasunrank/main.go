// Command-line driver for the atlasunrank library.
package main

import (
	crand "crypto/rand"
	"flag"
	"fmt"
	"math/big"
	mathrand "math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"atlasunrank"
)

var cmdVersion = "$Version: 1.0 $"

func main() {
	os.Exit(run())
}

func run() int {
	fs := flag.NewFlagSet("atlasunrank", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: %s [options] [item ...]\n", os.Args[0])
		fs.PrintDefaults()
	}

	var (
		opt0        = fs.Bool("0", false, "NUL-delimited parse with -f")
		optC        = fs.String("c", "", "count (0 = all)")
		optD        = fs.Bool("D", false, "debug (library stub)")
		optDdelim   = fs.String("d", "", "delimiter")
		optE        = fs.Bool("e", false, "empty set")
		optF        = fs.String("F", "", "find value for -X")
		optFile     = fs.Bool("f", false, "arguments are files")
		optI        = fs.String("i", "", "start index or 'random'")
		optK        = fs.String("k", "", "size or range min-max / min..max")
		optN        = fs.Bool("N", false, "print sequence numbers")
		optNargs    = fs.Uint("n", 0, "limit argv items")
		optO        = fs.Bool("o", false, "64-bit only (no arbitrary precision)")
		optP        = fs.String("P", "", "float precision for -X")
		optPrefix   = fs.String("p", "", "prefix")
		optQ        = fs.Bool("q", false, "quiet (-X)")
		optR        = fs.Bool("r", false, "arguments are ranges")
		optS        = fs.Bool("S", false, "silent (nop action)")
		optSuffix   = fs.String("s", "", "suffix")
		optT        = fs.Bool("t", false, "print total only")
		optV        = fs.Bool("v", false, "version")
		optX        = fs.String("X", "", "transform: add|sub|mul|divide")
		optZ        = fs.Bool("z", false, "NUL-terminated output")
	)

	fs.SetOutput(os.Stderr)
	if err := fs.Parse(splitGetoptSticky(expandCombinedShortOpts(os.Args[1:]))); err != nil {
		return 2
	}
	args := fs.Args()

	if *optV {
		v := cmdVersion
		if len(v) > 12 {
			v = v[10 : len(v)-2]
		}
		fmt.Printf("%s: %s (%s)\n", os.Args[0], v, atlasunrank.Version(atlasunrank.VersionShort))
		return 0
	}

	cfg := &atlasunrank.Config{}
	if *optD {
		cfg.Options |= atlasunrank.OptDebug
	}
	if *optE {
		cfg.Options |= atlasunrank.OptEmpty
	}
	if *optN {
		cfg.Options |= atlasunrank.OptNumbers
	}
	if *optZ {
		cfg.Options |= atlasunrank.OptNulPrint
	}
	if *opt0 {
		cfg.Options |= atlasunrank.OptNulParse
	}
	if *optDdelim != "" {
		cfg.Delimiter = *optDdelim
	}
	if *optPrefix != "" {
		cfg.Prefix = *optPrefix
	}
	if *optSuffix != "" {
		cfg.Suffix = *optSuffix
	}

	if *optK != "" {
		min, max, err := parseRange(*optK)
		if err != nil {
			fmt.Fprintf(os.Stderr, "-k: %v\n", err)
			return 1
		}
		cfg.SizeMin = min
		cfg.SizeMax = max
	}

	if *optC != "" {
		cu, cb, err := parseUintOrBig(*optC)
		if err != nil {
			fmt.Fprintf(os.Stderr, "-c: %v\n", err)
			return 1
		}
		cfg.Count = cu
		cfg.CountBN = cb
	}

	var nstart uint64
	var optRandi bool
	if *optI != "" {
		if isRandomOpt(*optI) {
			optRandi = true
		} else if strings.HasPrefix(*optI, "-") {
			u, err := strconv.ParseUint((*optI)[1:], 10, 64)
			if err != nil {
				fmt.Fprintf(os.Stderr, "-i: %v\n", err)
				return 1
			}
			nstart = u
		} else {
			su, sb, err := parseUintOrBig(*optI)
			if err != nil {
				fmt.Fprintf(os.Stderr, "-i: %v\n", err)
				return 1
			}
			cfg.Start = su
			cfg.StartBN = sb
		}
	}

	if len(args) == 0 && !*optE {
		fmt.Fprintf(os.Stderr, "argument required unless `-e'\n")
		fs.Usage()
		return 1
	}

	if (*optF != "" || *optP != "") && *optX == "" {
		fmt.Fprintf(os.Stderr, "`-X op' required with -F or -P\n")
		return 1
	}
	if *opt0 && !*optFile {
		fmt.Fprintf(os.Stderr, "`-f' required when using `-0'\n")
		return 1
	}

	nitems := uint32(len(args))
	if *optNargs > 0 {
		nitems = uint32(*optNargs)
		if nitems > uint32(len(args)) {
			nitems = uint32(len(args))
		}
	}
	args = args[:nitems]

	fileInput := useFileForInput(os.Args[1:], *optFile, *optR)

	var ritems uint64
	var rangeMetaOK bool
	if *optR && !fileInput {
		var err error
		ritems, err = countRangeItems(args)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			return 1
		}
		rangeMetaOK = true
	}

	printTotal := func(n uint32) int {
		if *optO {
			tot, err := atlasunrank.Count(cfg, n)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				return 1
			}
			if !*optS {
				ending := "\n"
				if (cfg.Options & atlasunrank.OptNulPrint) != 0 {
					ending = ""
				}
				fmt.Printf("%d%s", tot, ending)
			}
			return 0
		}
		tot := atlasunrank.CountBN(cfg, n)
		if tot == nil {
			if !*optS {
				fmt.Print("0")
				if (cfg.Options & atlasunrank.OptNulPrint) == 0 {
					fmt.Println()
				}
			}
			return 0
		}
		if !*optS {
			ending := "\n"
			if (cfg.Options & atlasunrank.OptNulPrint) != 0 {
				ending = ""
			}
			fmt.Printf("%s%s", tot.String(), ending)
		}
		return 0
	}

	// `-t -r`: use virtual item count without expanding ranges.
	if *optT && rangeMetaOK {
		return printTotal(uint32(ritems))
	}

	var items []string
	switch {
	case fileInput:
		var all []string
		for _, path := range args {
			part, _, err := atlasunrank.ParseFile(cfg, path, 0)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
				return 1
			}
			all = append(all, part...)
		}
		items = all
	case *optR:
		var err error
		items, err = expandRanges(args)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			return 1
		}
	default:
		items = args
	}

	n := uint32(len(items))
	if *optT {
		return printTotal(n)
	}

	if *optX != "" {
		fmt.Fprintf(os.Stderr, "-X transforms: not implemented\n")
		return 1
	}

	if *optS {
		cfg.Action = func(*atlasunrank.Config, uint64, uint32, []string) int { return 0 }
		cfg.ActionBN = func(*atlasunrank.Config, *big.Int, uint32, []string) int { return 0 }
		cfg.Options &^= atlasunrank.OptNumbers
	}

	if optRandi {
		mathrand.Seed(time.Now().UnixNano())
		if *optO {
			tot, err := atlasunrank.Count(cfg, n)
			if err != nil {
				fmt.Fprintf(os.Stderr, "-i random: %v\n", err)
				return 1
			}
			if tot == 0 {
				return 1
			}
			cfg.Start = mathrand.Uint64()%tot + 1
		} else {
			tot := atlasunrank.CountBN(cfg, n)
			if tot == nil || tot.Sign() <= 0 {
				fmt.Fprintf(os.Stderr, "-i random: could not count\n")
				return 1
			}
			r, err := crand.Int(crand.Reader, tot)
			if err != nil {
				fmt.Fprintf(os.Stderr, "-i random: %v\n", err)
				return 1
			}
			cfg.StartBN = new(big.Int).Add(r, big.NewInt(1))
		}
	} else if nstart != 0 {
		tot, err := atlasunrank.Count(cfg, n)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			return 1
		}
		if tot > nstart {
			cfg.Start = tot - nstart + 1
		} else {
			cfg.Start = 0
		}
	}

	if *optO {
		if cfg.CountBN != nil && cfg.CountBN.Sign() > 0 && cfg.Count == 0 {
			fmt.Fprintf(os.Stderr, "-c: value exceeds 64-bit limit with -o\n")
			return 1
		}
		if cfg.StartBN != nil && cfg.StartBN.Cmp(big.NewInt(0)) > 0 && cfg.Start == 0 && nstart == 0 {
			if cfg.StartBN.BitLen() > 64 {
				fmt.Fprintf(os.Stderr, "-i: value exceeds 64-bit limit with -o\n")
				return 1
			}
			cfg.Start = cfg.StartBN.Uint64()
		}
		_, err := atlasunrank.Enumerate(cfg, n, items)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			return 1
		}
	} else {
		if cfg.Start > 0 && cfg.StartBN == nil {
			cfg.StartBN = new(big.Int).SetUint64(cfg.Start)
		}
		if cfg.Count > 0 && (cfg.CountBN == nil || cfg.CountBN.Sign() == 0) {
			cfg.CountBN = new(big.Int).SetUint64(cfg.Count)
		}
		_, err := atlasunrank.EnumerateBN(cfg, n, items)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			return 1
		}
	}

	_ = optQ
	_ = optF
	_ = optP
	return 0
}

// isRandomOpt reports whether -i value is a non-empty prefix of "random".
func isRandomOpt(s string) bool {
	if s == "" {
		return false
	}
	const w = "random"
	if len(s) > len(w) {
		return false
	}
	return w[:len(s)] == s
}

// parseRange accepts sizes, "min-max", "min..max", and "-N" / "..-N" where -N
// means (UINT_MAX - N) (max set size for n items).
func parseRange(s string) (min, max uint32, err error) {
	if s == "" {
		return 0, 0, strconv.ErrSyntax
	}
	nlen := numlenK(s)
	optlen := len(s)
	if nlen == 0 {
		return 0, 0, strconv.ErrSyntax
	}
	if nlen != optlen && rangeLenK(s, nlen, optlen) != optlen {
		return 0, 0, strconv.ErrSyntax
	}

	const u32max = ^uint32(0)
	var ull uint64
	leadingMinus := s[0] == '-'
	if leadingMinus {
		ull, err = strconv.ParseUint(s[1:nlen], 10, 64)
		if err != nil {
			return 0, 0, err
		}
		if ull > uint64(u32max) {
			return 0, 0, strconv.ErrRange
		}
		min = u32max - uint32(ull)
	} else {
		ull, err = strconv.ParseUint(s[:nlen], 10, 64)
		if err != nil {
			return 0, 0, err
		}
		if ull > uint64(u32max) {
			return 0, 0, strconv.ErrRange
		}
		min = uint32(ull)
	}

	cp := nlen
	if cp == optlen {
		if leadingMinus {
			max = uint32(ull)
		} else {
			max = min
		}
		return min, max, nil
	}

	if len(s) >= cp+2 && s[cp] == '.' && s[cp+1] == '.' {
		rem := s[cp+2:]
		if rem == "" {
			return 0, 0, strconv.ErrSyntax
		}
		if rem[0] == '-' {
			u2, e := strconv.ParseUint(rem[1:], 10, 64)
			if e != nil {
				return 0, 0, e
			}
			if u2 > uint64(u32max) {
				return 0, 0, strconv.ErrRange
			}
			max = u32max - uint32(u2)
		} else {
			u2, e := strconv.ParseUint(rem, 10, 64)
			if e != nil {
				return 0, 0, e
			}
			if u2 > uint64(u32max) {
				return 0, 0, strconv.ErrRange
			}
			max = uint32(u2)
		}
		return min, max, nil
	}

	if s[cp] == '-' {
		rem := s[cp+1:]
		u2, e := strconv.ParseUint(rem, 10, 64)
		if e != nil {
			return 0, 0, e
		}
		if u2 > uint64(u32max) {
			return 0, 0, strconv.ErrRange
		}
		max = uint32(u2)
		return min, max, nil
	}

	return 0, 0, strconv.ErrSyntax
}

// numlenK returns the length of a leading signed decimal token (-?[0-9]+).
func numlenK(s string) int {
	if s == "" {
		return 0
	}
	if s[0] == '-' {
		n := 0
		for i := 1; i < len(s); i++ {
			if s[i] < '0' || s[i] > '9' {
				break
			}
			n++
		}
		if n == 0 {
			return 0
		}
		return 1 + n
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			break
		}
		n++
	}
	return n
}

func unumlenK(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			break
		}
		n++
	}
	return n
}

// rangeLenK returns the byte length of a valid range suffix after the first number.
func rangeLenK(s string, nlen, slen int) int {
	if nlen == 0 {
		return 0
	}
	if nlen == slen {
		return nlen
	}
	cp := nlen
	if cp >= slen {
		return 0
	}
	if s[cp] == '-' {
		cp++
		if cp >= slen {
			return 0
		}
		d := unumlenK(s[cp:])
		if d == 0 {
			return 0
		}
		return nlen + 1 + d
	}
	if cp+2 <= slen && s[cp] == '.' && s[cp+1] == '.' {
		cp += 2
		if cp > slen {
			return 0
		}
		rem := s[cp:slen]
		rlen := numlenK(rem)
		if rlen == 0 {
			return 0
		}
		return nlen + 2 + rlen
	}
	return 0
}

func parseUintOrBig(s string) (uint64, *big.Int, error) {
	u, err := strconv.ParseUint(s, 10, 64)
	if err == nil {
		return u, new(big.Int).SetUint64(u), nil
	}
	bi, ok := new(big.Int).SetString(s, 10)
	if !ok || bi.Sign() < 0 {
		return 0, nil, strconv.ErrSyntax
	}
	return 0, bi, nil
}
