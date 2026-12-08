package main

import (
	"math/big"
)

// EncontrarRaizPrimitiva determina a menor raiz primitiva g módulo p (sendo p primo).
func EncontrarRaizPrimitiva(primo *big.Int, fatoresPrimosDePMenos1 []*big.Int) *big.Int {
	um := big.NewInt(1)
	dois := big.NewInt(2)
	primoMenosUm := new(big.Int).Sub(primo, um)

	candidatoARaiz := new(big.Int).Set(dois)

	for candidatoARaiz.Cmp(primo) < 0 {
		ehRaizPrimitiva := true

		// A ordem da raiz primitiva em Z_p deve ser (p-1). Logo, para qualquer divisor próprio de (p-1),
		// o resultado da exponenciação não pode ser 1.
		for _, fator := range fatoresPrimosDePMenos1 {
			expoente := new(big.Int).Div(primoMenosUm, fator)
			resultado := new(big.Int).Exp(candidatoARaiz, expoente, primo)

			if resultado.Cmp(um) == 0 {
				ehRaizPrimitiva = false
				break
			}
		}

		if ehRaizPrimitiva {
			return candidatoARaiz
		}

		candidatoARaiz.Add(candidatoARaiz, um)
	}

	return nil
}
