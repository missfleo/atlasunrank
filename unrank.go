package atlasunrank

import (
	"math/big"
	"syscall"
)

// UnrankLex fills indices for 0-based localRank in lexicographic order (ascending indices).
func UnrankLex(n, r uint32, localRank uint64, indices []uint32) error {
	if r == 0 {
		return nil
	}
	if r > n || int(r) > len(indices) {
		return syscall.EINVAL
	}
	k := localRank
	prev := uint32(0)
	sub := &Config{SizeMin: 0, SizeMax: 0}
	for i := uint32(0); i < r; i++ {
		ri := r - i - 1
		var cum uint64
		var t uint32
		for t = prev; t <= n-ri-1; t++ {
			var bc uint64
			if ri == 0 {
				bc = 1
			} else {
				sub.SizeMin = ri
				sub.SizeMax = ri
				var err error
				bc, err = Count(sub, n-t-1)
				if err != nil || bc == 0 {
					return syscall.ERANGE
				}
			}
			if cum > ^uint64(0)-bc {
				return syscall.ERANGE
			}
			cum += bc
			if cum > k {
				indices[i] = t
				k -= cum - bc
				prev = t + 1
				break
			}
		}
		if t > n-ri-1 {
			return syscall.ERANGE
		}
	}
	return nil
}

// UnrankLexBN is the arbitrary-precision unranker.
func UnrankLexBN(n, r uint32, localRank *big.Int, indices []uint32) error {
	if localRank == nil {
		return syscall.EINVAL
	}
	if r == 0 {
		return nil
	}
	if r > n || int(r) > len(indices) {
		return syscall.EINVAL
	}
	k := new(big.Int).Set(localRank)
	cum := big.NewInt(0)
	tmp := big.NewInt(0)
	prev := uint32(0)
	sub := &Config{SizeMin: 0, SizeMax: 0}
	for i := uint32(0); i < r; i++ {
		ri := r - i - 1
		cum.SetInt64(0)
		var t uint32
		for t = prev; t <= n-ri-1; t++ {
			var bc *big.Int
			if ri == 0 {
				bc = big.NewInt(1)
			} else {
				sub.SizeMin = ri
				sub.SizeMax = ri
				bc = CountBN(sub, n-t-1)
				if bc == nil {
					return syscall.ERANGE
				}
			}
			cum.Add(cum, bc)
			if cum.Cmp(k) > 0 {
				indices[i] = t
				tmp.Sub(cum, bc)
				k.Sub(k, tmp)
				prev = t + 1
				break
			}
		}
		if t > n-ri-1 {
			return syscall.ERANGE
		}
	}
	return nil
}
