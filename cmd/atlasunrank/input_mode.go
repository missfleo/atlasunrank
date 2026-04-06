package main

// useFileForInput: -f and -r clear each other; whichever appears
// last on the command line wins when both are set.
func useFileForInput(origArgs []string, optFile, optR bool) bool {
	if !optFile {
		return false
	}
	if !optR {
		return true
	}
	lastF, lastR := -1, -1
	st := splitGetoptSticky(origArgs)
	for i, a := range st {
		switch a {
		case "-f":
			lastF = i
		case "-r":
			lastR = i
		}
	}
	return lastF > lastR
}
