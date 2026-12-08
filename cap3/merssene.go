package main

import (
	"math/big"
)

func MersenneNumber(n int64) *big.Int {
	// (1 << n) - 1
	res := new(big.Int).Lsh(big.NewInt(1), uint(n))
	return res.Sub(res, big.NewInt(1))
}