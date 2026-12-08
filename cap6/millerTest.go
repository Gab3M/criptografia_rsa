package main

import (
	"math/big"
)

// MillerPasses realiza o teste de Miller para uma base `b`.
// Retorna true se o teste for inconclusivo (n pode ser primo),
// ou false se n for definitivamente composto com relação à base b.
func MillerPasses(n, b *big.Int) bool {
	two := big.NewInt(2)
	// Trivial: se n é par ou menor que 2
	if n.Cmp(two) < 0 {
		return false
	}
	if n.Cmp(two) == 0 {
		return true
	}
	if new(big.Int).Mod(n, two).Cmp(big.NewInt(0)) == 0 {
		return false
	}

	// n-1 = 2^k * q
	nMinus1 := new(big.Int).Sub(n, big.NewInt(1))
	q := new(big.Int).Set(nMinus1)
	k := 0
	for new(big.Int).Mod(q, two).Cmp(big.NewInt(0)) == 0 {
		q.Div(q, two)
		k++
	}

	// r = b^q mod n
	r := new(big.Int).Exp(b, q, n)
	if r.Cmp(big.NewInt(1)) == 0 || r.Cmp(nMinus1) == 0 {
		return true
	}

	for i := 1; i < k; i++ {
		r.Exp(r, two, n)
		if r.Cmp(nMinus1) == 0 {
			return true
		}
	}

	return false
}

// retorna uma string descrevendo o resultado do teste para uma base.
func MillerTest(n, b *big.Int) string {
	if MillerPasses(n, b) {
		return "teste inconclusivo"
	}
	return "n é composto"
}
