package main

import (
	"fmt"
	"math/big"
)

func main() {
	fmt.Println("=== Capítulo 10: Teste de Lucas e Raízes Primitivas ===")

	// Testando com o número primo 11.
	// n-1 = 10, e os fatores primos de 10 são 2 e 5.
	numeroN := big.NewInt(41)
	fatoresDeNMenos1 := []*big.Int{big.NewInt(2), big.NewInt(5)}

	ehPrimo := TesteDePrimalidadeLucas(numeroN, fatoresDeNMenos1)
	fmt.Printf("O número %s é primo segundo o Teste de Lucas? %v\n", numeroN.String(), ehPrimo)

	if ehPrimo {
		raiz := EncontrarRaizPrimitiva(numeroN, fatoresDeNMenos1)
		if raiz != nil {
			fmt.Printf("A menor raiz primitiva módulo %s é: %s\n", numeroN.String(), raiz.String())
		}
	}
}
