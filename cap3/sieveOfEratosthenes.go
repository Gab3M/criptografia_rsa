package main

import (
	"math/big"
)

// Retorna uma lista de todos os primos até n.
func SieveOfEratosthenes(n int64) []*big.Int {
	if n < 2 {
		return nil
	}
	
	primes := []*big.Int{big.NewInt(2)}
	if n == 2 {
		return primes
	}

	// Etapa 1: Cria um vetor para números ímpares entre 3 e n 
	// O tamanho é (n-1)/2. Índice j corresponde ao número 2j+1.
	size := (n - 1) / 2
	v := make([]byte, size+1)
	for i := range v {
		v[i] = 1 // 1 significa "potencialmente primo"
	}

	// P começa em 3
	var p int64 = 3

	// Etapa 2 e 4: Loop principal do crivo 
	for p*p <= n {
		idx := (p - 1) / 2
		if v[idx] == 1 {
			// Riscar múltiplos de p começando de p*p
			// Incremento de 2p para saltar apenas para ímpares
			for t := p * p; t <= n; t += 2 * p {
				v[(t-1)/2] = 0
			}
		}
		p += 2
	}

	// Coletar os resultados 
	for j := int64(1); j <= size; j++ {
		if v[j] == 1 {
			primes = append(primes, big.NewInt(2*j+1))
		}
	}
	return primes
}