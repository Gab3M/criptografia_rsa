package main

import (
	"crypto/rand"
	"math/big"
)

type RSAKey struct {
	N *big.Int // Chave Pública (n)
	E *big.Int // Expoente Público (e)
	D *big.Int // Chave Privada (d)
}

func GenerateKey(bits int) (*RSAKey, error) {
	// 1. Escolher dois primos grandes p e q
	p, _ := rand.Prime(rand.Reader, bits/2)
	q, _ := rand.Prime(rand.Reader, bits/2)

	// 2. n = p * q
	n := new(big.Int).Mul(p, q)

	// 3. Calcular a função totiente phi(n) = (p-1)(q-1)
	pMinus1 := new(big.Int).Sub(p, big.NewInt(1))
	qMinus1 := new(big.Int).Sub(q, big.NewInt(1))
	phi := new(big.Int).Mul(pMinus1, qMinus1)

	// 4. Escolher e (comumente 65537) tal que mdc(e, phi) = 1
	// A escolha de e = 65537 é comum porque é um número primo e tem propriedades que tornam a criptografia mais eficiente computacionalmente.
	e := big.NewInt(65537)

	// 5. Calcular d (inverso multiplicativo de e mod phi)
	d := new(big.Int).ModInverse(e, phi)

	return &RSAKey{N: n, E: e, D: d}, nil
}
