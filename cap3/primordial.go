package main

import (
	"math/big"
)

func Primorial(p int64) *big.Int {
	primes := SieveOfEratosthenes(p)
	res := big.NewInt(1)
	for _, pr := range primes {
		res.Mul(res, pr)
	}
	return res
}

// FactorialFormula calcula p# + 1 (usado na prova de Euclides)
func FactorialFormula(p int64) *big.Int {
	res := Primorial(p)
	return res.Add(res, big.NewInt(1))
}