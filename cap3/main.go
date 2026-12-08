package main

import (
	"fmt"
)

// Função auxiliar para encurtar strings muito longas com segurança
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func main() {
	fmt.Println("====================================================")
	fmt.Println("DEMONSTRAÇÃO: ALGORITMOS DO CAPÍTULO 3")
	fmt.Println("Livro: Números Inteiros e Criptografia RSA (Coutinho)")
	fmt.Println("====================================================")

	// 1. Crivo de Eratóstenes
	limite := int64(100)
	primos := SieveOfEratosthenes(limite)
	fmt.Printf("[1] Crivo de Eratóstenes (Primos até %d):\n", limite)
	fmt.Printf("%v\n\n", primos)

	// 2. Número de Mersenne M(31)
	nMersenne := int64(31)
	m31 := MersenneNumber(nMersenne)
	fmt.Printf("[2] Número de Mersenne M(%d):\n", nMersenne)
	fmt.Printf("M31 = %s\n", m31)
	fmt.Printf("É provavelmente primo? %v\n\n", m31.ProbablyPrime(20))

	// 3. Números de Fermat
	fmt.Println("[3] Números de Fermat:")

	f4 := FermatNumber(4)
	fmt.Printf("F(4) = %s (Primo: %v)\n", f4, f4.ProbablyPrime(20))

	f5 := FermatNumber(5)
	fmt.Printf("F(5) = %s (Primo: %v)\n", truncate(f5.String(), 20), f5.ProbablyPrime(20))

	// 4. Primoriais e a Prova de Euclides
	pBase := int64(17)
	candidato := FactorialFormula(pBase)
	fmt.Printf("\n[4] Fórmula de Euclides (p# + 1):\n")
	fmt.Printf("Primorial de %d# + 1 = %s\n", pBase, candidato)
	fmt.Printf("Este número é primo? %v\n", candidato.ProbablyPrime(20))

	fmt.Println("\n====================================================")
}
