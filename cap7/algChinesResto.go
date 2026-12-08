package main

import (
	"math/big"
)

// SolucaoChinesa resolve um sistema de duas congruências para m e n coprimos
func SolucaoChinesa(a, m, b, n *big.Int) *big.Int {
	// Usa o Algoritmo Euclidiano Estendido para achar alpha e beta
	// tal que alpha*m + beta*n = 1
	alpha, _, _ := ExtendedGCD(m, n)

	// x = a + m * alpha * (b - a)
	diff := new(big.Int).Sub(b, a)
	term := new(big.Int).Mul(m, alpha)
	term.Mul(term, diff)

	x := new(big.Int).Add(a, term)

	// Retorna x mod (m*n) para a solução única em Z_mn
	mn := new(big.Int).Mul(m, n)
	return x.Mod(x, mn)
}

// ExtendedGCD implementa o algoritmo euclidiano estendido
func ExtendedGCD(a, b *big.Int) (x, y, d *big.Int) {
	x, y, d = new(big.Int), new(big.Int), new(big.Int)
	d.GCD(x, y, a, b)
	return x, y, d
}
