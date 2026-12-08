package main

import (
	"fmt"
	"math/big"
)

func EuclidianoEstendido(a, b *big.Int) (d, x, y *big.Int) {
	// Inicialização das variáveis conforme a tabela de recursão
	x0, x1 := big.NewInt(1), big.NewInt(0)
	y0, y1 := big.NewInt(0), big.NewInt(1)
	r0, r1 := new(big.Int).Set(a), new(big.Int).Set(b)

	q := new(big.Int)
	temp := new(big.Int)

	for r1.Sign() != 0 {
		// Calcula quociente e resto: r0 = q*r1 + r_next 
		q.DivMod(r0, r1, temp)
		
		// Atualiza restos: r0 = r1, r1 = resto
		r0.Set(r1)
		r1.Set(temp)

		// Atualiza x: x_next = x0 - q*x1 
		temp.Mul(q, x1)
		temp.Sub(x0, temp)
		x0.Set(x1)
		x1.Set(temp)

		// Atualiza y: y_next = y0 - q*y1 
		temp.Mul(q, y1)
		temp.Sub(y0, temp)
		y0.Set(y1)
		y1.Set(temp)
	}

	return r0, x0, y0 // r0 é o MDC, x0 e y0 são os coeficientes
}

func main() {
	// Exemplo Algoritmo Euclidiano Estendido (a=1234, b=54) 
	a := big.NewInt(1234)
	b := big.NewInt(54)
	d, alpha, beta := EuclidianoEstendido(a, b)
	fmt.Printf("MDC(%v, %v) = %v | Coeficientes: alpha=%v, beta=%v\n", a, b, d, alpha, beta)
}