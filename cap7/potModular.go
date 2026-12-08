package main

import (
	"math/big"
)

// ModularExp calcula (a^e) mod n usando o método de exponenciação rápida
func ModularExp(a, e, n *big.Int) *big.Int {

	// Inicializa A, E e P
	A := new(big.Int).Set(a)
	E := new(big.Int).Set(e)
	P := big.NewInt(1)

	// Loop enquanto E > 0
	for E.Cmp(big.NewInt(0)) > 0 {
		// Se E é ímpar
		if E.Mod(E, big.NewInt(2)).Cmp(big.NewInt(1)) == 0 {
			// P = (P * A) mod n
			P.Mul(P, A).Mod(P, n)
			// E = E - 1
			E.Sub(E, big.NewInt(1))
		}
		// E = E / 2
		E.Div(E, big.NewInt(2))
		// A = (A * A) mod n
		A.Mul(A, A).Mod(A, n)
	}
	return P
}
