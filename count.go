package atlasunrank

import (
	"math/big"
	"syscall"
)

// Count returns the total number of combinations for config and nitems.
func Count(config *Config, nitems uint32) (uint64, error) {
	if nitems == 0 {
		return 0, nil
	}
	showEmpty := config != nil && (config.Options&OptEmpty) != 0
	setinit, setdone := uint32(1), nitems
	if config != nil && (config.SizeMin != 0 || config.SizeMax != 0) {
		setinit = config.SizeMin
		setdone = config.SizeMax
	}
	if setinit == 0 {
		setinit = 1
	}
	if setdone == 0 {
		setdone = 1
	}
	if setinit > nitems && setdone > nitems {
		return 0, nil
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
	dist := int64(setinit) - int64(setdone)
	if dist < 0 {
		dist = -dist
	}
	if dist >= 64 {
		return 0, syscall.ERANGE
	}

	if (setinit == 1 && setdone == nitems) || (setinit == nitems && setdone == 1) {
		if showEmpty {
			if nitems >= 64 {
				return 0, syscall.ERANGE
			}
			return uint64(1) << nitems, nil
		}
		if nitems >= 64 {
			return ^uint64(0), nil
		}
		return (uint64(1) << nitems) - 1, nil
	}

	var count uint64
	if showEmpty {
		count = 1
	}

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

	addNcombos := func() error {
		if !z.IsUint64() {
			return syscall.ERANGE
		}
		nc := z.Uint64()
		if nc == 0 {
			return syscall.ERANGE
		}
		if nc > ^uint64(0)-count {
			return syscall.ERANGE
		}
		count += nc
		return nil
	}

	if nextset > 0 {
		for curset := setinit; curset <= setdone; curset++ {
			z.Mul(z, big.NewInt(i))
			i--
			z.Quo(z, big.NewInt(int64(k)))
			k++
			if err := addNcombos(); err != nil {
				return 0, err
			}
			_ = curset
		}
	} else {
		for curset := setinit; curset >= setdone; curset += uint32(nextset) {
			if err := addNcombos(); err != nil {
				return 0, err
			}
			k--
			i++
			z.Mul(z, big.NewInt(int64(k)))
			z.Quo(z, big.NewInt(i))
			_ = curset
		}
	}

	return count, nil
}

// CountBN is the arbitrary-precision total count.
func CountBN(config *Config, nitems uint32) *big.Int {
	if nitems == 0 {
		return nil
	}
	showEmpty := config != nil && (config.Options&OptEmpty) != 0
	setinit, setdone := uint32(1), nitems
	if config != nil && (config.SizeMin != 0 || config.SizeMax != 0) {
		setinit = config.SizeMin
		setdone = config.SizeMax
	}
	if setinit == 0 {
		setinit = 1
	}
	if setdone == 0 {
		setdone = 1
	}
	if setinit > nitems && setdone > nitems {
		return nil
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

	count := big.NewInt(0)
	if (setinit == 1 && setdone == nitems) || (setinit == nitems && setdone == 1) {
		one := big.NewInt(1)
		if showEmpty {
			count.Lsh(one, uint(nitems))
			return count
		}
		count.Lsh(one, uint(nitems))
		count.Sub(count, one)
		return count
	}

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

	if nextset > 0 {
		for curset := setinit; curset <= setdone; curset++ {
			ncombos.Mul(ncombos, big.NewInt(i))
			i--
			ncombos.Quo(ncombos, big.NewInt(int64(k)))
			k++
			count.Add(count, ncombos)
			_ = curset
		}
	} else {
		for curset := setinit; curset >= setdone; curset += uint32(nextset) {
			count.Add(count, ncombos)
			k--
			i++
			ncombos.Mul(ncombos, big.NewInt(int64(k)))
			ncombos.Quo(ncombos, big.NewInt(i))
			_ = curset
		}
	}
	return count
}
