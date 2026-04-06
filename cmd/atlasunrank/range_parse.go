package main

import (
	"fmt"
	"strconv"
	"strings"
)

func uNumLen(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			break
		}
		n++
	}
	return n
}

func uRangeLen(s string, nlen, slen int) int {
	if nlen == 0 {
		return 0
	}
	if nlen == slen {
		return nlen
	}
	cp := s[nlen:]
	if strings.HasPrefix(cp, "-") {
		cp = cp[1:]
		if cp == "" {
			return 0
		}
		return nlen + uNumLen(cp) + 1
	}
	if strings.HasPrefix(cp, "..") {
		cp = cp[2:]
		rlen := uNumLen(cp)
		if rlen == 0 {
			return 0
		}
		return nlen + rlen + 2
	}
	return 0
}

// parseURange parses unsigned ranges (leading '-' invalid).
func parseURange(s string) (min, max uint32, err error) {
	if s == "" || s[0] == '-' {
		return 0, 0, strconv.ErrSyntax
	}
	nlen := uNumLen(s)
	optlen := len(s)
	if (nlen != optlen && uRangeLen(s, nlen, optlen) != optlen) {
		return 0, 0, strconv.ErrSyntax
	}
	first, e := strconv.ParseUint(s[:nlen], 10, 32)
	if e != nil {
		return 0, 0, e
	}
	min = uint32(first)
	max = min
	cp := s[nlen:]
	if cp == "" {
		return min, max, nil
	}
	if strings.HasPrefix(cp, "..") {
		cp = cp[2:]
		second, e2 := strconv.ParseUint(cp, 10, 32)
		if e2 != nil {
			return 0, 0, e2
		}
		max = uint32(second)
		return min, max, nil
	}
	if cp[0] == '-' {
		second, e2 := strconv.ParseUint(cp[1:], 10, 32)
		if e2 != nil {
			return 0, 0, e2
		}
		max = uint32(second)
		return min, max, nil
	}
	return 0, 0, strconv.ErrSyntax
}

// countRangeItems returns the virtual item count for -r argv (sum of range sizes).
func countRangeItems(args []string) (uint64, error) {
	var ritems uint64
	for _, arg := range args {
		rstart, rstop, err := parseURange(arg)
		if err != nil {
			return 0, fmt.Errorf("-r: %w `%s`", err, arg)
		}
		if uNumLen(arg) == len(arg) {
			rstop = rstart
			rstart = 1
		}
		var span uint64
		if rstart <= rstop {
			span = uint64(rstop-rstart) + 1
		} else {
			span = uint64(rstart-rstop) + 1
		}
		if ritems > ^uint64(0)-span {
			return 0, fmt.Errorf("-r: Too many items")
		}
		ritems += span
		if ritems > uint64(^uint32(0)) {
			return 0, fmt.Errorf("-r: Too many items")
		}
	}
	return ritems, nil
}

// expandRanges expands each -r argv into explicit item strings (integer ranges only).
func expandRanges(args []string) ([]string, error) {
	ritems, err := countRangeItems(args)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, ritems)
	for _, arg := range args {
		rstart, rstop, err := parseURange(arg)
		if err != nil {
			return nil, err
		}
		if uNumLen(arg) == len(arg) {
			rstop = rstart
			rstart = 1
		}
		if rstart <= rstop {
			for num := rstart; num <= rstop; num++ {
				out = append(out, formatU32(num))
			}
		} else {
			for num := rstart; num >= rstop; num-- {
				out = append(out, formatU32(num))
			}
		}
	}
	return out, nil
}

func formatU32(n uint32) string {
	return strconv.FormatUint(uint64(n), 10)
}

