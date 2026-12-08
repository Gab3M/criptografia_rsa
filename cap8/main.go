package main

import (
	"fmt"
	"math/big"
)

func main() {
	fmt.Println("=== Capítulo 8: Ordem de um Elemento no Grupo Multiplicativo ===")
	base := big.NewInt(3)
	modulo := big.NewInt(7)

	ordem := CalcularOrdemElemento(base, modulo)
	if ordem != nil {
		fmt.Printf("A ordem de %s módulo %s é: %s\n", base.String(), modulo.String(), ordem.String())
	} else {
		fmt.Println("O elemento e o módulo não são coprimos.")
	}
}
