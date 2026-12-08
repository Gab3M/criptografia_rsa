package main

import (
	"math/big"
)

// TesteLucasLehmer verifica a primalidade do número de Mersenne M_p = 2^p - 1.
// A entrada p deve ser um número primo ímpar.
func TesteLucasLehmer(potenciaPrimo *big.Int) bool {
	dois := big.NewInt(2)

	if potenciaPrimo.Cmp(dois) == 0 {
		return true // M_2 = 3 é primo
	}

	// Passo 1: Calcular o Número de Mersenne (M_p = 2^p - 1)
	numeroDeMersenne := new(big.Int).Exp(dois, potenciaPrimo, nil)
	numeroDeMersenne.Sub(numeroDeMersenne, big.NewInt(1))

	// Passo 2: Iniciar a sequência S_0 = 4
	sequenciaAtual := big.NewInt(4)

	limiteDoLaco := new(big.Int).Sub(potenciaPrimo, big.NewInt(2))
	contador := big.NewInt(0)
	um := big.NewInt(1)

	// Passo 3: S_k = (S_{k-1}^2 - 2) mod M_p
	for contador.Cmp(limiteDoLaco) < 0 {
		sequenciaAtual.Mul(sequenciaAtual, sequenciaAtual)
		sequenciaAtual.Sub(sequenciaAtual, dois)
		sequenciaAtual.Mod(sequenciaAtual, numeroDeMersenne)

		contador.Add(contador, um)
	}

	// Passo 4: M_p é primo se, e somente se, S_{p-2} == 0
	return sequenciaAtual.Cmp(big.NewInt(0)) == 0
}
