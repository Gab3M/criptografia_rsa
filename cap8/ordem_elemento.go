package main

import (
	"math/big"
)

// CalcularOrdemElemento encontra o menor inteiro k > 0 tal que base^k ≡ 1 (mod modulo).
// A base e o módulo devem ser primos entre si.
func CalcularOrdemElemento(base *big.Int, modulo *big.Int) *big.Int {
	um := big.NewInt(1)
	mdc := new(big.Int).GCD(nil, nil, base, modulo)

	if mdc.Cmp(um) != 0 {
		// Elementos não coprimos não pertencem ao grupo multiplicativo U(n), portanto não têm ordem
		return nil
	}

	ordemCalculada := big.NewInt(1)
	potenciaAtual := new(big.Int).Set(base)
	potenciaAtual.Mod(potenciaAtual, modulo)

	// Continua multiplicando a base até que potênciaAtual ≡ 1 (mod modulo)
	for potenciaAtual.Cmp(um) != 0 {
		potenciaAtual.Mul(potenciaAtual, base)
		potenciaAtual.Mod(potenciaAtual, modulo)
		ordemCalculada.Add(ordemCalculada, um)
	}

	return ordemCalculada
}
