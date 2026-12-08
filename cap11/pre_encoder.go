package main

import (
	"fmt"
	"math/big"
	"strings"
)

// PreEncode transforma string em array de big.Int limitados pelo tamanho de N
func PreEncode(message string, n *big.Int) []*big.Int {
	message = strings.ToUpper(message)
	var numericStr strings.Builder

	// Tabela de conversão
	for _, char := range message {
		if char >= 'A' && char <= 'Z' {
			numericStr.WriteString(fmt.Sprintf("%d", char-'A'+10))
		} else if char == ' ' {
			numericStr.WriteString("99")
		}
	}

	fullStr := numericStr.String()

	// Determinar o tamanho máximo do bloco em base 10 suportado por N
	maxLen := len(n.String()) - 1

	// Garantir que a quebra ocorra sempre em pares para não cortar um código ao meio
	// Isso também previne que o bloco comece com '0' (já que códigos vão de 10 a 35 e 99)
	if maxLen%2 != 0 {
		maxLen--
	}
	if maxLen < 2 {
		maxLen = 2
	}

	var blocks []*big.Int
	for i := 0; i < len(fullStr); i += maxLen {
		end := i + maxLen
		if end > len(fullStr) {
			end = len(fullStr)
		}
		blockStr := fullStr[i:end]
		blockInt, _ := new(big.Int).SetString(blockStr, 10)
		blocks = append(blocks, blockInt)
	}
	return blocks
}
