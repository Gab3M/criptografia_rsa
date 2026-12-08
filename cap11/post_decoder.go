package main

import (
	"math/big"
	"strconv"
	"strings"
)

// PostDecode reconstrói a string original a partir dos blocos numéricos decifrados
func PostDecode(blocks []*big.Int) string {
	var fullStr strings.Builder
	for _, block := range blocks {
		fullStr.WriteString(block.String())
	}

	str := fullStr.String()
	var decoded strings.Builder

	// Lê de 2 em 2 dígitos e reverte para a tabela original
	for i := 0; i < len(str)-1; i += 2 {
		codeStr := str[i : i+2]
		code, _ := strconv.Atoi(codeStr)
		if code >= 10 && code <= 35 {
			decoded.WriteByte(byte(code - 10 + 'A'))
		} else if code == 99 {
			decoded.WriteByte(' ')
		}
	}
	return decoded.String()
}
