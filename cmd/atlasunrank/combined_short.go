package main

import "strings"

// getopt(3) option string for this CLI: "0c:Dd:eF:fi:k:Nn:oP:p:qrSs:tvX:z"
var shortOptBitmap [256]bool

func init() {
	for _, c := range []byte("0cDdeFfikNnPpqrsStvXz") {
		shortOptBitmap[c] = true
	}
}

func optTakesArg(c byte) bool {
	switch c {
	case 'c', 'd', 'F', 'i', 'k', 'n', 'P', 'p', 's', 'X':
		return true
	default:
		return false
	}
}

// expandCombinedShortOpts splits BSD-style clusters like "-tk" into "-t" "-k"
// and attaches required arguments from the rest of the token or the next argv element.
//
// Tokens containing '=' are left unchanged. Single-flag tokens ("-t") are unchanged.
func expandCombinedShortOpts(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			out = append(out, args[i:]...)
			break
		}
		parts, extra, ok := parseShortCluster(args, i)
		if ok {
			out = append(out, parts...)
			i += extra
			continue
		}
		out = append(out, a)
	}
	return out
}

func parseShortCluster(args []string, i int) (parts []string, extraConsumed int, ok bool) {
	a := args[i]
	if len(a) < 3 || a[0] != '-' || a[1] == '-' {
		return nil, 0, false
	}
	if strings.Contains(a, "=") {
		return nil, 0, false
	}
	rest := a[1:]
	if len(rest) < 2 {
		return nil, 0, false
	}
	if !shortClusterValid(args, i) {
		return nil, 0, false
	}
	j := 0
	for j < len(rest) {
		c := rest[j]
		if !optTakesArg(c) {
			parts = append(parts, "-"+string(c))
			j++
			continue
		}
		suffix := rest[j+1:]
		if suffix != "" {
			parts = append(parts, "-"+string(c), suffix)
			return parts, 0, true
		}
		parts = append(parts, "-"+string(c), args[i+1])
		return parts, 1, true
	}
	return parts, 0, true
}

func shortClusterValid(args []string, i int) bool {
	a := args[i]
	rest := a[1:]
	j := 0
	for j < len(rest) {
		c := rest[j]
		if !shortOptBitmap[c] {
			return false
		}
		if !optTakesArg(c) {
			j++
			continue
		}
		suffix := rest[j+1:]
		if suffix != "" {
			return true
		}
		return i+1 < len(args)
	}
	return true
}
