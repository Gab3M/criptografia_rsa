package cap1

import (
	"fmt"
	"math/big"
)

// ---------------------------------------------------------
// 1. Algoritmo da Divisão
// ---------------------------------------------------------

func DivisionAlgorithmNaive(a, b *big.Int) (q, r *big.Int) {
	// Constante Zero para comparações
	zero := big.NewInt(0)

	// Verificação: b <= 0
	if b.Cmp(zero) <= 0 {
		panic("O divisor deve ser positivo para este algoritmo pedagógico")
	}

	q = big.NewInt(0)
	r = new(big.Int).Set(a)
	one := big.NewInt(1)

	// Laço: enquanto r >= b
	for r.Cmp(b) >= 0 {
		// r = r - b
		r.Sub(r, b)

		// q = q + 1
		q.Add(q, one)
	}

	// Retorna os ponteiros para os resultados
	return q, r
}

func main() {
	// Inicialização
	a := new(big.Int)
	b := new(big.Int)

	fmt.Println("\n--- Algoritmo da Divisão (Naive/Subtração) com Big Int ---")
	fmt.Print("Digite o dividendo (a): ")
	fmt.Scan(a)
	fmt.Print("Digite o divisor (b): ")
	fmt.Scan(b)

	// Executa o algoritmo
	q, r := DivisionAlgorithmNaive(a, b)

	fmt.Printf("Resultado: %s / %s = %s com resto %s\n", a.String(), b.String(), q.String(), r.String())

	// ---------------------------------------------------------
	// Verificação: a == b * q + r
	// ---------------------------------------------------------

	check := new(big.Int).Mul(b, q)

	// check = check + r
	check.Add(check, r)

	// Compara check com a
	if check.Cmp(a) != 0 {
		fmt.Printf("Erro: A verificação falhou! Obtido: %s, Esperado: %s\n", check.String(), a.String())
	} else {
		fmt.Println("Verificação bem-sucedida: a = b*q + r")
	}
}
