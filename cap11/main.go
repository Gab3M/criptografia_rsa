package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"strings"
)

func main() {
	fmt.Println("[*] Gerando chaves RSA (2048 bits)...")
	key, err := GenerateKey(2048)
	if err != nil {
		fmt.Println("Erro ao gerar chave:", err)
		return
	}

	// Receber mensagem do terminal
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Digite a mensagem a ser codificada (apenas letras e espaços): ")
	message, _ := reader.ReadString('\n')
	message = strings.TrimSpace(message)

	// 1. Pré-Codificação
	fmt.Println("\n--- 1. Pré-Codificação ---")
	blocks := PreEncode(message, key.N)
	fmt.Printf("A mensagem foi quebrada em %d bloco(s) numérico(s):\n", len(blocks))
	for i, b := range blocks {
		fmt.Printf("Bloco %d: %s\n", i+1, b.String())
	}

	// 2. Criptografia
	fmt.Println("\n--- 2. Criptografia ---")
	var cipherBlocks []*big.Int
	for i, b := range blocks {
		cipher := Encrypt(b, key.E, key.N)
		cipherBlocks = append(cipherBlocks, cipher)
		// Exibimos apenas o começo do criptograma para não poluir o terminal
		fmt.Printf("Criptograma %d: %s...\n", i+1, cipher.String()[:25])
	}

	// 3. Decodificação (Decriptação + Pós-Decodificação)
	fmt.Println("\n--- 3. Decodificação ---")
	var decryptedBlocks []*big.Int
	for _, c := range cipherBlocks {
		decrypted := Decrypt(c, key.D, key.N)
		decryptedBlocks = append(decryptedBlocks, decrypted)
	}

	finalMessage := PostDecode(decryptedBlocks)
	fmt.Printf("Mensagem decodificada: %s\n", finalMessage)
}
