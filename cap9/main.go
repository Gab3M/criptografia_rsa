package main

import (
	"fmt"
	"math/big"
)

func main() {
	fmt.Println("=== Capítulo 9: Teste de Lucas-Lehmer para Primos de Mersenne ===")
	// Testando o expoente primo 7 (M_7 = 2^7 - 1 = 127)
	expoentePrimo := big.NewInt(10003)

	isPrimo := TesteLucasLehmer(expoentePrimo)
	if isPrimo {
		fmt.Printf("M_%s é primo!\n", expoentePrimo.String())
	} else {
		fmt.Printf("M_%s é composto.\n", expoentePrimo.String())
	}
}
