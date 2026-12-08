package main

import (
	"fmt"
	"math/big"
)

func main() {
	// Exemplo: x ≡ 3 (mod 5) e x ≡ 4 (mod 7)
	a, m := big.NewInt(3), big.NewInt(5)
	b, n := big.NewInt(4), big.NewInt(7)

	fmt.Printf("--- Testes Capítulo 7 (Algoritmo Chinês) ---\n")
	fmt.Printf("Sistema:\n  x ≡ %s (mod %s)\n  x ≡ %s (mod %s)\n", a, m, b, n)

	sol := SolucaoChinesa(a, m, b, n)
	fmt.Printf("Solução única x mod %d: %s\n", new(big.Int).Mul(m, n), sol)

	// Exemplo do Satélite (Seção 2): x ≡ 1 (mod 13), x ≡ 4 (mod 15)
	fmt.Printf("\n--- Exemplo dos Satélites (Parcial) ---\n")
	satA, satM := big.NewInt(1), big.NewInt(13)
	satB, satN := big.NewInt(4), big.NewInt(15)
	solSat := SolucaoChinesa(satA, satM, satB, satN)
	fmt.Printf("Solução para as duas primeiras órbitas: %s (mod 195)\n", solSat)
}
