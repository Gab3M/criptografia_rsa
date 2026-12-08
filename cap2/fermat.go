package main

import (
	"fmt"
	"math/big"
)


func FatoracaoFermat(n *big.Int) (f1, f2 *big.Int) {
	// n deve ser ímpar 
	if new(big.Int).Mod(n, big.NewInt(2)).Sign() == 0 {
		return big.NewInt(2), new(big.Int).Div(n, big.NewInt(2))
	}

	// x = [sqrt(n)] 
	x := new(big.Int).Sqrt(n)
	if new(big.Int).Mul(x, x).Cmp(n) == 0 {
		return new(big.Int).Set(x), new(big.Int).Set(x)
	}
	x.Add(x, big.NewInt(1)) // Inicia busca logo acima da raiz 

	ySquare := new(big.Int)
	y := new(big.Int)
	limit := new(big.Int).Add(n, big.NewInt(1))
	limit.Div(limit, big.NewInt(2)) // O algoritmo para em (n+1)/2 

	for x.Cmp(limit) <= 0 {
		// y^2 = x^2 - n 
		ySquare.Mul(x, x)
		ySquare.Sub(ySquare, n)

		// Verifica se ySquare é um quadrado perfeito 
		y.Sqrt(ySquare)
		temp := new(big.Int).Mul(y, y)
		
		if temp.Cmp(ySquare) == 0 {
			// Fatores encontrados: x-y e x+y 
			f1 = new(big.Int).Sub(x, y)
			f2 = new(big.Int).Add(x, y)
			return f1, f2
		}
		x.Add(x, big.NewInt(1)) // Incrementar x de um em um 
	}

	return nil, nil // n é primo
}

func main() {
	// Exemplo de fatoração de Fermat
	n := big.NewInt(1342127)
	f1, f2 := FatoracaoFermat(n)
	if f1 != nil {
		fmt.Printf("Fatores de %v: %v e %v\n", n, f1, f2)
	} else {
		fmt.Printf("%v é primo\n", n)
	}
}