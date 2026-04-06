package main

// splitGetoptSticky splits single argv tokens like `-d:` or `-k3` into two
// arguments `-d` `:` and `-k` `3`, matching common getopt(3) glued-argument behavior.
// Go's flag package otherwise treats `-d:` as an unknown flag name.
func splitGetoptSticky(args []string) []string {
	var out []string
	for _, a := range args {
		if a == "--" {
			out = append(out, a)
			continue
		}
		if len(a) >= 3 && a[0] == '-' && a[1] != '-' {
			op := a[1]
			// options that take a glued argument (see getopt optstring)
			switch op {
			case 'c', 'd', 'F', 'i', 'k', 'n', 'P', 'p', 's', 'X':
				if a[2] == '=' {
					out = append(out, a)
					continue
				}
				out = append(out, "-"+string(op), a[2:])
				continue
			}
		}
		out = append(out, a)
	}
	return out
}
