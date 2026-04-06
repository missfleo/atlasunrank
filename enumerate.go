package atlasunrank

import (
	"math/big"
	"syscall"
)

// Enumerate runs combination generation; default action is Print if nil.
func Enumerate(config *Config, nitems uint32, items []string) (int, error) {
	action := func(cfg *Config, seq uint64, ni uint32, it []string) int {
		if cfg != nil && cfg.Action != nil {
			return cfg.Action(cfg, seq, ni, it)
		}
		return Print(cfg, seq, ni, it)
	}

	var docount bool
	var count uint64
	var useO1, o1Done bool
	var isEmpty bool
	var rSeek uint32
	var localRank uint64
	seq := uint64(1)
	startCombo := uint64(1)

	var showEmpty bool
	setinit, setdone := uint32(1), nitems
	if config != nil {
		if config.Count != 0 {
			docount = true
			count = config.Count
		}
		if (config.Options & OptEmpty) != 0 {
			showEmpty = true
		}
		if config.SizeMin != 0 || config.SizeMax != 0 {
			setinit = config.SizeMin
			setdone = config.SizeMax
		}
		if config.Start > 1 {
			useO1 = true
			var err error
			isEmpty, rSeek, localRank, err = DecomposeUint64(config, nitems, config.Start)
			if err != nil {
				return -1, err
			}
			seq = config.Start
		}
	}

	if !showEmpty {
		if nitems == 0 {
			return 0, nil
		}
		if _, err := Count(config, nitems); err != nil {
			return -1, err
		}
	}

	if setinit == 0 {
		setinit = 1
	}
	if setdone == 0 {
		setdone = 1
	}
	if setinit > nitems {
		setinit = nitems
	}
	if setdone > nitems {
		setdone = nitems
	}
	nextset := int8(1)
	if setinit > setdone {
		nextset = -1
	}

	if nextset > 0 && showEmpty {
		if useO1 && isEmpty {
			if rv := action(config, seq, 0, nil); rv != 0 {
				return rv, nil
			}
			seq++
			o1Done = true
			if docount {
				if count <= 1 {
					return 0, nil
				}
				count--
			}
		} else {
			if rv := action(config, seq, 0, nil); rv != 0 {
				return rv, nil
			}
			seq++
			if docount {
				if count <= 1 {
					return 0, nil
				}
				count--
			}
		}
	}

	if nitems == 0 {
		return 0, nil
	}

	setmax := setdone
	if setinit > setmax {
		setmax = setinit
	}
	// C allocates setmax cells; the self-similarity loop writes setnums[curset]
	// Extra slot avoids bounds issues when indexing working storage.
	tabLen := setmax + 1
	curitems := make([]string, setmax)
	setnums := make([]uint32, tabLen)
	setnumsBackend := make([]uint32, tabLen)

	i := int64(nitems)
	var k uint32 = 1
	z := big.NewInt(1)
	p := setinit - 1
	if nextset < 0 {
		p = setinit
	}
	var kk uint32
	for kk = 1; kk <= p; kk++ {
		z.Mul(z, big.NewInt(i))
		i--
		z.Quo(z, big.NewInt(int64(kk)))
		k = kk + 1
	}

	for curset := setinit; (nextset > 0 && curset <= setdone) || (nextset < 0 && curset >= setdone); curset += uint32(nextset) {
		if nextset > 0 {
			z.Mul(z, big.NewInt(i))
			i--
			z.Quo(z, big.NewInt(int64(k)))
			k++
		}

		if !z.IsUint64() {
			return -1, syscall.ERANGE
		}
		ncombos := z.Uint64()
		if ncombos == 0 {
			return -1, syscall.ERANGE
		}

		if useO1 && !o1Done {
			if curset != rSeek {
				if nextset < 0 {
					k--
					i++
					z.Mul(z, big.NewInt(int64(k)))
					z.Quo(z, big.NewInt(i))
				}
				continue
			}
			if err := UnrankLex(nitems, rSeek, localRank, setnums[:curset]); err != nil {
				return -1, err
			}
			var n uint32
			for n = 0; n < curset; n++ {
				curitems[n] = items[setnums[n]]
			}
			pidx := uint32(0)
			for n = curset; n > 0; n-- {
				setnumsBackend[pidx] = nitems - n
				pidx++
			}
			if rv := action(config, seq, curset, curitems[:curset]); rv != 0 {
				return rv, nil
			}
			seq++
			o1Done = true
			if docount {
				if count <= 1 {
					return 0, nil
				}
				count--
			}
			startCombo = localRank + 1
		} else {
			var n uint32
			for n = 0; n < curset; n++ {
				curitems[n] = items[n]
			}
			if rv := action(config, seq, curset, curitems[:curset]); rv != 0 {
				return rv, nil
			}
			seq++
			if docount {
				if count <= 1 {
					return 0, nil
				}
				count--
			}
			for n = 0; n < curset; n++ {
				setnums[n] = n
			}
			pidx := uint32(0)
			for n = curset; n > 0; n-- {
				setnumsBackend[pidx] = nitems - n
				pidx++
			}
			startCombo = 1
		}

		for combo := startCombo; combo < ncombos; combo++ {
			setnumsLast := curset
			var n uint32
			for n = curset; n > 0; n-- {
				setpos := setnums[n-1]
				setposBackend := setnumsBackend[n-1]
				setnumsLast = n - 1
				if setpos < setposBackend {
					break
				}
			}
			seed := setnums[setnumsLast]
			for n = setnumsLast; n <= curset; n++ {
				setnums[n] = seed + n - setnumsLast + 1
			}
			for n = 0; n < curset; n++ {
				curitems[n] = items[setnums[n]]
			}
			if rv := action(config, seq, curset, curitems[:curset]); rv != 0 {
				return rv, nil
			}
			seq++
			if docount {
				if count <= 1 {
					return 0, nil
				}
				count--
			}
		}

		if nextset < 0 {
			k--
			i++
			z.Mul(z, big.NewInt(int64(k)))
			z.Quo(z, big.NewInt(i))
		}
	}

	if nextset < 0 && showEmpty {
		if !docount || count > 0 {
			if rv := action(config, seq, 0, nil); rv != 0 {
				return rv, nil
			}
		}
	}

	return 0, nil
}
