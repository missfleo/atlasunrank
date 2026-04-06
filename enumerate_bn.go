package atlasunrank

import (
	"math/big"
	"syscall"
)

// EnumerateBN is the arbitrary-precision enumerator. If StartBN is set to a value
// > 1 and DecomposeBN fails, an error is returned.
func EnumerateBN(config *Config, nitems uint32, items []string) (int, error) {
	action := func(cfg *Config, seq *big.Int, ni uint32, it []string) int {
		if cfg != nil && cfg.ActionBN != nil {
			return cfg.ActionBN(cfg, seq, ni, it)
		}
		return PrintBN(cfg, seq, ni, it)
	}

	var docount bool
	count := big.NewInt(0)
	var useO1, o1Done bool
	var isEmpty bool
	var rSeek uint32
	localRankBN := big.NewInt(0)
	seq := big.NewInt(0)

	var showEmpty bool
	setinit, setdone := uint32(1), nitems
	if config != nil {
		if config.CountBN != nil && config.CountBN.Sign() > 0 {
			docount = true
			count.Set(config.CountBN)
		}
		if (config.Options & OptEmpty) != 0 {
			showEmpty = true
		}
		if config.SizeMin != 0 || config.SizeMax != 0 {
			setinit = config.SizeMin
			setdone = config.SizeMax
		}
		if config.StartBN != nil && config.StartBN.Sign() > 0 {
			if config.StartBN.Cmp(big.NewInt(1)) > 0 {
				var err error
				isEmpty, rSeek, localRankBN, err = DecomposeBN(config, nitems, config.StartBN)
				if err != nil {
					return -1, err
				}
				useO1 = true
				seq.Set(config.StartBN)
			}
		}
	}

	if !showEmpty {
		if nitems == 0 {
			return 0, nil
		}
		if CountBN(config, nitems) == nil {
			return -1, syscall.ERANGE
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
			o1Done = true
			if docount {
				count.Sub(count, big.NewInt(1))
				if count.Sign() <= 0 {
					return 0, nil
				}
			}
		} else {
			seq.Add(seq, big.NewInt(1))
			if rv := action(config, seq, 0, nil); rv != 0 {
				return rv, nil
			}
			if docount {
				count.Sub(count, big.NewInt(1))
				if count.Sign() <= 0 {
					return 0, nil
				}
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
	tabLen := setmax + 1
	curitems := make([]string, setmax)
	setnums := make([]uint32, tabLen)
	setnumsBackend := make([]uint32, tabLen)

	combo := big.NewInt(1)
	ncombos := big.NewInt(1)
	i := int64(nitems)
	var k uint32 = 1
	p := setinit - 1
	if nextset < 0 {
		p = setinit
	}
	var kk uint32
	for kk = 1; kk <= p; kk++ {
		ncombos.Mul(ncombos, big.NewInt(i))
		i--
		ncombos.Quo(ncombos, big.NewInt(int64(kk)))
		k = kk + 1
	}

	for curset := setinit; (nextset > 0 && curset <= setdone) || (nextset < 0 && curset >= setdone); curset += uint32(nextset) {
		if nextset > 0 {
			ncombos.Mul(ncombos, big.NewInt(i))
			i--
			ncombos.Quo(ncombos, big.NewInt(int64(k)))
			k++
		}

		if useO1 && !o1Done {
			if curset != rSeek {
				if nextset < 0 {
					k--
					i++
					ncombos.Mul(ncombos, big.NewInt(int64(k)))
					ncombos.Quo(ncombos, big.NewInt(i))
				}
				continue
			}
			if err := UnrankLexBN(nitems, rSeek, localRankBN, setnums[:curset]); err != nil {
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
			seq.Add(seq, big.NewInt(1))
			o1Done = true
			if docount {
				count.Sub(count, big.NewInt(1))
				if count.Sign() <= 0 {
					return 0, nil
				}
			}
			combo.Set(new(big.Int).Add(localRankBN, big.NewInt(1)))
		} else {
			var n uint32
			for n = 0; n < curset; n++ {
				curitems[n] = items[n]
			}
			seq.Add(seq, big.NewInt(1))
			if rv := action(config, seq, curset, curitems[:curset]); rv != 0 {
				return rv, nil
			}
			if docount {
				count.Sub(count, big.NewInt(1))
				if count.Sign() <= 0 {
					return 0, nil
				}
			}
			for n = 0; n < curset; n++ {
				setnums[n] = n
			}
			pidx := uint32(0)
			for n = curset; n > 0; n-- {
				setnumsBackend[pidx] = nitems - n
				pidx++
			}
			combo.SetInt64(1)
		}

		for combo.Cmp(ncombos) < 0 {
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
			seq.Add(seq, big.NewInt(1))
			if rv := action(config, seq, curset, curitems[:curset]); rv != 0 {
				return rv, nil
			}
			if docount {
				count.Sub(count, big.NewInt(1))
				if count.Sign() <= 0 {
					return 0, nil
				}
			}
			combo.Add(combo, big.NewInt(1))
		}

		if nextset < 0 {
			k--
			i++
			ncombos.Mul(ncombos, big.NewInt(int64(k)))
			ncombos.Quo(ncombos, big.NewInt(i))
		}
	}

	if nextset < 0 && showEmpty {
		if !docount || count.Sign() > 0 {
			seq.Add(seq, big.NewInt(1))
			if rv := action(config, seq, 0, nil); rv != 0 {
				return rv, nil
			}
		}
	}

	return 0, nil
}
