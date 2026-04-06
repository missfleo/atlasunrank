package atlasunrank

import (
	"math/big"
	"syscall"
)

// DecomposeUint64 maps a 1-based global sequence index to set size and local rank.
func DecomposeUint64(config *Config, nitems uint32, seq uint64) (isEmpty bool, r uint32, localRank uint64, err error) {
	if nitems == 0 || seq == 0 {
		return false, 0, 0, syscall.EINVAL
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
		return false, 0, 0, syscall.ERANGE
	}
	si, sd := setinit, setdone
	if si > nitems {
		si = nitems
	}
	if sd > nitems {
		sd = nitems
	}
	nextset := int8(1)
	if si > sd {
		nextset = -1
	}
	dist := int64(si) - int64(sd)
	if dist < 0 {
		dist = -dist
	}
	if dist >= 64 {
		return false, 0, 0, syscall.ERANGE
	}
	if (setinit == 1 && setdone == nitems) || (setinit == nitems && setdone == 1) {
		if showEmpty && nitems >= 64 {
			return false, 0, 0, syscall.ERANGE
		}
	}

	if showEmpty {
		if seq == 1 {
			return true, 0, 0, nil
		}
	}

	var offset uint64
	if showEmpty {
		offset = 1
	}

	i := int64(nitems)
	var k uint32 = 1
	z := big.NewInt(1)
	p := si - 1
	if nextset < 0 {
		p = si
	}
	var kk uint32
	for kk = 1; kk <= p; kk++ {
		z.Mul(z, big.NewInt(i))
		i--
		z.Quo(z, big.NewInt(int64(kk)))
		k = kk + 1
	}

	if nextset > 0 {
		for curset := si; curset <= sd; curset++ {
			z.Mul(z, big.NewInt(i))
			i--
			z.Quo(z, big.NewInt(int64(k)))
			k++
			if !z.IsUint64() {
				return false, 0, 0, syscall.ERANGE
			}
			nc := z.Uint64()
			if nc == 0 {
				return false, 0, 0, syscall.ERANGE
			}
			if seq <= offset+nc {
				return false, curset, seq - 1 - offset, nil
			}
			offset += nc
			_ = curset
		}
	} else {
		for curset := si; curset >= sd; curset += uint32(nextset) {
			if !z.IsUint64() {
				return false, 0, 0, syscall.ERANGE
			}
			nc := z.Uint64()
			if nc == 0 {
				return false, 0, 0, syscall.ERANGE
			}
			if seq <= offset+nc {
				return false, curset, seq - 1 - offset, nil
			}
			offset += nc
			k--
			i++
			z.Mul(z, big.NewInt(int64(k)))
			z.Quo(z, big.NewInt(i))
			_ = curset
		}
	}

	return false, 0, 0, syscall.ERANGE
}

// DecomposeBN is the arbitrary-precision decomposer. On success, localRankBN holds 0-based local rank.
func DecomposeBN(config *Config, nitems uint32, seq *big.Int) (isEmpty bool, r uint32, localRankBN *big.Int, err error) {
	if seq == nil || nitems == 0 || seq.Sign() <= 0 {
		return false, 0, nil, syscall.EINVAL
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
		return false, 0, nil, syscall.ERANGE
	}
	si, sd := setinit, setdone
	if si > nitems {
		si = nitems
	}
	if sd > nitems {
		sd = nitems
	}
	nextset := int8(1)
	if si > sd {
		nextset = -1
	}

	offset := big.NewInt(0)
	ncombos := big.NewInt(1)
	sum := big.NewInt(0)
	i := int64(nitems)
	var k uint32 = 1
	p := si - 1
	if nextset < 0 {
		p = si
	}
	var kk uint32
	for kk = 1; kk <= p; kk++ {
		ncombos.Mul(ncombos, big.NewInt(i))
		i--
		ncombos.Quo(ncombos, big.NewInt(int64(kk)))
		k = kk + 1
	}

	if showEmpty {
		if seq.Cmp(big.NewInt(1)) == 0 {
			return true, 0, big.NewInt(0), nil
		}
		offset.SetInt64(1)
	}

	if nextset > 0 {
		for curset := si; curset <= sd; curset++ {
			ncombos.Mul(ncombos, big.NewInt(i))
			i--
			ncombos.Quo(ncombos, big.NewInt(int64(k)))
			k++
			sum.Add(offset, ncombos)
			if seq.Cmp(sum) <= 0 {
				lr := new(big.Int).Sub(seq, big.NewInt(1))
				lr.Sub(lr, offset)
				return false, curset, lr, nil
			}
			offset.Add(offset, ncombos)
			_ = curset
		}
	} else {
		for curset := si; curset >= sd; curset += uint32(nextset) {
			sum.Add(offset, ncombos)
			if seq.Cmp(sum) <= 0 {
				lr := new(big.Int).Sub(seq, big.NewInt(1))
				lr.Sub(lr, offset)
				return false, curset, lr, nil
			}
			offset.Add(offset, ncombos)
			k--
			i++
			ncombos.Mul(ncombos, big.NewInt(int64(k)))
			ncombos.Quo(ncombos, big.NewInt(i))
			_ = curset
		}
	}

	return false, 0, nil, syscall.ERANGE
}
