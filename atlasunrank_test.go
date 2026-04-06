package atlasunrank

import (
	"bytes"
	"math/big"
	"testing"
)

func TestCountBNDecreasingSizes(t *testing.T) {
	cfg := &Config{SizeMin: 3, SizeMax: 1}
	bn := CountBN(cfg, 6)
	if bn == nil || bn.Cmp(big.NewInt(41)) != 0 {
		t.Fatalf("got %v want 41", bn)
	}
}

func TestCountDecreasingSizes(t *testing.T) {
	cfg := &Config{SizeMin: 3, SizeMax: 1}
	c, err := Count(cfg, 6)
	if err != nil {
		t.Fatal(err)
	}
	// C(6,3)+C(6,2)+C(6,1) in descending r order
	if c != 41 {
		t.Fatalf("got %d want 41", c)
	}
}

func TestCountChoose(t *testing.T) {
	cfg := &Config{SizeMin: 3, SizeMax: 3}
	c, err := Count(cfg, 6)
	if err != nil {
		t.Fatal(err)
	}
	if c != 20 {
		t.Fatalf("C(6,3) count got %d want 20", c)
	}
}

func TestDecomposeUnrankRoundtrip(t *testing.T) {
	cfg := &Config{SizeMin: 3, SizeMax: 3}
	for seq := uint64(1); seq <= 20; seq++ {
		empty, r, lr, err := DecomposeUint64(cfg, 6, seq)
		if err != nil {
			t.Fatalf("seq=%d decompose: %v", seq, err)
		}
		if empty || r != 3 {
			t.Fatalf("seq=%d unexpected empty=%v r=%d", seq, empty, r)
		}
		ix := make([]uint32, 3)
		if err := UnrankLex(6, 3, lr, ix); err != nil {
			t.Fatalf("seq=%d unrank: %v", seq, err)
		}
		if ix[0] >= ix[1] || ix[1] >= ix[2] {
			t.Fatalf("seq=%d not ascending %v", seq, ix)
		}
	}
}

func TestEnumerateOutputSeek6(t *testing.T) {
	cfg := &Config{SizeMin: 3, SizeMax: 3, Start: 6, Count: 1}
	var buf bytes.Buffer
	cfg.Action = func(c *Config, seq uint64, n uint32, items []string) int {
		return Fprint(&buf, c, seq, n, items)
	}
	items := []string{"A", "B", "C", "D", "E", "F"}
	if _, err := Enumerate(cfg, 6, items); err != nil {
		t.Fatal(err)
	}
	// Lex order: 6th combination of C(6,3) is (0,2,4) -> A C E.
	if got := buf.String(); got != "A C E\n" {
		t.Fatalf("got %q want \"A C E\\n\"", got)
	}
}

func TestEnumerateOutputSeek8(t *testing.T) {
	cfg := &Config{SizeMin: 3, SizeMax: 3, Start: 8, Count: 1}
	var buf bytes.Buffer
	cfg.Action = func(c *Config, seq uint64, n uint32, items []string) int {
		return Fprint(&buf, c, seq, n, items)
	}
	items := []string{"A", "B", "C", "D", "E", "F"}
	if _, err := Enumerate(cfg, 6, items); err != nil {
		t.Fatal(err)
	}
	if got := buf.String(); got != "A D E\n" {
		t.Fatalf("got %q want \"A D E\\n\"", got)
	}
}

func TestCountBNFullSet(t *testing.T) {
	cfg := &Config{}
	bn := CountBN(cfg, 3)
	if bn == nil || bn.Cmp(big.NewInt(7)) != 0 { // 2^3-1
		t.Fatalf("got %v", bn)
	}
}
