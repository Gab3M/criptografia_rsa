package main

import (
	"math/big"
)

func FermatNumber(n uint) *big.Int {
	// 2^n = (1 << n)                                           
	exp := new(big.Int).Lsh(big.NewInt(1), n)
	// 2^(2^n)
	res := new(big.Int).Lsh(big.NewInt(1), uint(exp.Uint64()))
	// 2^(2^n) + 1
	return res.Add(res, big.NewInt(1))
}