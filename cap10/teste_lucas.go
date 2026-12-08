package main

import (
	"math/big"
)

// TesteDePrimalidadeLucas verifica se n é inquestionavelmente primo.
// Requer como entrada o número n e uma lista contendo os fatores primos de (n - 1).
func TesteDePrimalidadeLucas(n *big.Int, fatoresPrimosDeNMenos1 []*big.Int) bool {
	um := big.NewInt(1)
	dois := big.NewInt(2)
	nMenosUm := new(big.Int).Sub(n, um)

	baseCandidata := new(big.Int).Set(dois) // Inicia com a = 2

	for baseCandidata.Cmp(n) < 0 {
		// Condição 1 do Teste de Lucas: a^(n-1) ≡ 1 (mod n)
		condicao1 := new(big.Int).Exp(baseCandidata, nMenosUm, n)
		if condicao1.Cmp(um) != 0 {
			baseCandidata.Add(baseCandidata, um)
			continue
		}

		passouNaCondicao2 := true

		// Condição 2 do Teste de Lucas: a^((n-1)/q) ≢ 1 (mod n) para todo fator q de n-1
		for _, fatorQ := range fatoresPrimosDeNMenos1 {
			expoenteDivQ := new(big.Int).Div(nMenosUm, fatorQ)
			resultadoExponenciacao := new(big.Int).Exp(baseCandidata, expoenteDivQ, n)

			if resultadoExponenciacao.Cmp(um) == 0 {
				passouNaCondicao2 = false
				break
			}
		}

		if passouNaCondicao2 {
			// Se encontrou uma base que passa em ambas as condições, o número é primo
			return true
		}

		baseCandidata.Add(baseCandidata, um)
	}

	return false
}
