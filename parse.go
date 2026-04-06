package atlasunrank

import (
	"io"
	"os"
	"strings"
)

const parseFragsize = 512

// Parse reads items from fd-like stream: splits on delimiter (NUL, or first char of Delimiter, or newline).
// max == 0 means unlimited item count.
func Parse(config *Config, data []byte, max uint32) ([]string, uint32, error) {
	delim := byte('\n')
	if config != nil {
		if (config.Options & OptNulParse) != 0 {
			delim = 0
		} else if config.Delimiter != "" {
			delim = config.Delimiter[0]
		}
	}
	if len(data) == 0 {
		return nil, 0, nil
	}
	// Trim trailing newline like C chomp
	if data[len(data)-1] == '\n' {
		data = data[:len(data)-1]
	}
	var parts []string
	start := 0
	for i := 0; i < len(data); i++ {
		if data[i] != delim {
			continue
		}
		parts = append(parts, string(data[start:i]))
		start = i + 1
		if max > 0 && uint32(len(parts)) >= max {
			return parts, uint32(len(parts)), nil
		}
		if len(parts)%parseFragsize == 0 {
			// grow pattern like C (preallocate)
		}
	}
	if start < len(data) {
		parts = append(parts, string(data[start:]))
	}
	return parts, uint32(len(parts)), nil
}

// ParseFile reads path ("-" means stdin); returns owned []string slices into one backing buffer.
func ParseFile(config *Config, path string, max uint32) ([]string, uint32, error) {
	var raw []byte
	var err error
	if path == "" || path == "-" {
		raw, err = io.ReadAll(os.Stdin)
	} else {
		raw, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, 0, err
	}
	return Parse(config, raw, max)
}

// ParseLines splits on newlines only (simplified file reader).
func ParseLines(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := strings.TrimSuffix(string(raw), "\n")
	if s == "" {
		return nil, nil
	}
	return strings.Split(s, "\n"), nil
}
