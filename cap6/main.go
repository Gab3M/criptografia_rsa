package main

import (
	"fmt"
	"math/big"
)

func main() {
	// Exemplo do livro: 341 é pseudoprimo na base 2 (11 * 31)
	n := big.NewInt(341)
	base := big.NewInt(2)

	fmt.Printf("--- Testes Capítulo 6 (n=%s, base=%s) ---\n", n, base)
	fmt.Printf("Teste de Fermat: %v (se true, n pode ser primo ou pseudoprimo)\n", IsPseudoprime(n, base))
	fmt.Printf("Teste de Miller (base %s): %s\n", base, MillerTest(n, base))

	// Exemplo: Número de Carmichael 561
	n2 := big.NewInt(561)
	fmt.Printf("\n--- Teste com Número de Carmichael (n=561) ---\n")
	fmt.Printf("Teste de Miller (base 2): %s\n", MillerTest(n2, base))
}
