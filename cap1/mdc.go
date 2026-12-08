package cap1

import (
	"fmt"
	"math/big"
)

// ---------------------------------------------------------
// 2. Algoritmo Euclidiano (MDC) com math/big
// ---------------------------------------------------------

func EuclideanAlgorithm(a, b *big.Int) *big.Int {

	x := new(big.Int).Abs(a)
	y := new(big.Int).Abs(b)

	// Variável temporária para armazenar o resto
	rem := new(big.Int)

	// Enquanto y != 0
	// O método Sign() retorna 0 se o número for zero.
	for y.Sign() != 0 {
		// Calcula o resto: rem = x % y
		rem.Rem(x, y)

		// O novo 'x' recebe o valor do antigo 'y'
		x.Set(y)

		// O novo 'y' recebe o valor do resto calculado
		y.Set(rem)
	}

	// Retorna o resultado (que agora está em x)
	return x
}

func main() {
	// Inicializa variáveis como big.Int vazios
	a := new(big.Int)
	b := new(big.Int)

	fmt.Println("\n--- Algoritmo Euclidiano (MDC) com Big Int ---")
	fmt.Print("Digite o primeiro número (a): ")
	fmt.Scan(a)

	fmt.Print("Digite o segundo número (b): ")
	fmt.Scan(b)

	// Passamos os ponteiros para a função
	mdc := EuclideanAlgorithm(a, b)

	fmt.Printf("MDC(%s, %s) = %s\n", a.String(), b.String(), mdc.String())

	// Exemplo manual (34 e 21 originais) convertidos para BigInt
	fN := big.NewInt(34)
	fN1 := big.NewInt(21)

	fmt.Printf("MDC(%s, %s) [Fibonacci] = %s\n", fN, fN1, EuclideanAlgorithm(fN, fN1))
}
