package main

import "math/big"

// Encrypt cifra uma mensagem m (como big.Int) usando a chave pública (e, n)
func Encrypt(m, e, n *big.Int) *big.Int {
	return new(big.Int).Exp(m, e, n)
}

// Decrypt decifra um criptograma c usando a chave privada (d, n)
func Decrypt(c, d, n *big.Int) *big.Int {
	return new(big.Int).Exp(c, d, n)
}
