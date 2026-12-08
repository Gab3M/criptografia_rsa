package main

import (
	"math/big"
)

func IsPseudoprime(n, b *big.Int) bool {

	nMinus1 := new(big.Int).Sub(n, big.NewInt(1))

	// b^(n-1) mod n
	res := new(big.Int).Exp(b, nMinus1, n)

	// Se b^(n-1) ≡ 1 (mod n), n passa no teste (pode ser primo ou pseudoprimo)
	return res.Cmp(big.NewInt(1)) == 0
}
