# Criptografia RSA em Go

Implementações em **Go** dos algoritmos de teoria dos números estudados no livro
*Números Inteiros e Criptografia RSA*, de S. C. Coutinho. O código está organizado
por capítulo e vai do algoritmo da divisão até um sistema **RSA completo**, com
geração de chaves, cifragem e decifragem de mensagens.

Todos os algoritmos usam o pacote `math/big`, que permite trabalhar com inteiros de
tamanho arbitrário (essencial para RSA, em que os números têm centenas de dígitos).

> ⚠️ **Projeto educacional.** O RSA implementado aqui é o RSA "de livro", sem
> *padding* (como OAEP) e sem as proteções de uma biblioteca criptográfica real.
> Serve para estudar como o algoritmo funciona, **não** para proteger dados de verdade.

---

## 📚 Conteúdo

| Pasta | Tema | O que está implementado |
|-------|------|-------------------------|
| `cap1`  | Algoritmos fundamentais | Algoritmo da divisão (por subtrações sucessivas) e algoritmo euclidiano para o MDC |
| `cap2`  | Euclides estendido e fatoração | Algoritmo euclidiano estendido (MDC + coeficientes α e β) e método de fatoração de Fermat |
| `cap3`  | Números primos | Crivo de Eratóstenes, números de Mersenne, números de Fermat, primorial e `p# + 1` (prova de Euclides) |
| `cap6`  | Pseudoprimos | Teste de Fermat (pseudoprimos) e teste de Miller |
| `cap7`  | Sistemas de congruências | Teorema chinês do resto para duas congruências e exponenciação modular rápida |
| `cap8`  | Grupos | Ordem de um elemento módulo *n* |
| `cap9`  | Primos de Mersenne | Teste de Lucas-Lehmer |
| `cap10` | Teste de Lucas e raízes primitivas | Teste de primalidade de Lucas e busca da menor raiz primitiva módulo *p* |
| `cap11` | **Criptografia RSA** | Geração de chaves de 2048 bits, pré-codificação, cifragem, decifragem e pós-decodificação |

---

## 🛠️ Requisitos

- [Go](https://go.dev/dl/) **1.25** ou superior
- Nenhuma dependência externa: só a biblioteca padrão do Go

---

## ▶️ Como executar

Clone o repositório:

```bash
git clone https://github.com/Gab3M/criptografia_rsa.git
cd criptografia_rsa
```

**Capítulos 3, 6, 7, 8, 9, 10 e 11:** entre na pasta e rode o programa.

```bash
cd cap11
go run .
```

**Capítulo 2:** cada arquivo tem seu próprio `main`, então execute um de cada vez.

```bash
cd cap2
go run euclidEst.go
go run fermat.go
```

**Capítulo 1:** os arquivos estão no pacote `cap1` e contêm as funções
`DivisionAlgorithmNaive` e `EuclideanAlgorithm`, que podem ser reaproveitadas em
outros programas.

---

## 🔐 Como funciona o RSA (`cap11`)

**Geração das chaves** (`key.go`)
1. Gera dois primos aleatórios `p` e `q` de 1024 bits cada.
2. Calcula `n = p · q`.
3. Calcula `φ(n) = (p − 1)(q − 1)`.
4. Usa o expoente público `e = 65537`.
5. Calcula a chave privada `d`, o inverso de `e` módulo `φ(n)`.

**Pré-codificação** (`pre_encoder.go`)
Cada letra vira um número de dois dígitos (`A = 10`, `B = 11`, …, `Z = 35`) e o espaço
vira `99`. Os números são concatenados e a sequência é dividida em blocos menores
que `n`.

**Cifragem e decifragem** (`rsa.go`)
- Cifrar: `c = mᵉ mod n`
- Decifrar: `m = cᵈ mod n`

**Pós-decodificação** (`post_decoder.go`)
Os blocos decifrados são lidos de dois em dois dígitos e convertidos de volta em letras.

> A mensagem deve conter apenas **letras e espaços**. Acentos, números e pontuação
> são descartados na pré-codificação.

### Exemplo de execução

```
$ go run .
[*] Gerando chaves RSA (2048 bits)...
Digite a mensagem a ser codificada (apenas letras e espaços): ola mundo

--- 1. Pré-Codificação ---
A mensagem foi quebrada em 1 bloco(s) numérico(s):
Bloco 1: 242110992230231324

--- 2. Criptografia ---
Criptograma 1: 2761047887540300742664321...

--- 3. Decodificação ---
Mensagem decodificada: OLA MUNDO
```

O criptograma muda a cada execução, porque as chaves são geradas aleatoriamente.

---

## 🧪 O que os outros exemplos mostram

- **cap2:** `MDC(1234, 54) = 2`, com `α = −7` e `β = 160`. A fatoração de Fermat de
  `1342127` resulta em `1051 × 1277`.
- **cap3:** primos até 100, `M₃₁ = 2147483647` (primo), `F₄ = 65537` (primo),
  `F₅` (composto) e `17# + 1 = 510511` (composto).
- **cap6:** `341 = 11 × 31` passa no teste de Fermat na base 2 (é um pseudoprimo),
  mas o teste de Miller mostra que é composto. O mesmo acontece com o número de
  Carmichael `561`.
- **cap7:** o sistema `x ≡ 3 (mod 5)`, `x ≡ 4 (mod 7)` tem solução `x = 18 (mod 35)`.
- **cap8:** a ordem de 3 módulo 7 é 6.
- **cap9:** o teste de Lucas-Lehmer aplicado ao expoente 10003.
- **cap10:** 41 é primo pelo teste de Lucas, e sua menor raiz primitiva é 6.

---

## 📁 Estrutura

```
criptografia_rsa/
├── cap1/   div.go, mdc.go
├── cap2/   euclidEst.go, fermat.go
├── cap3/   main.go, sieveOfEratosthenes.go, merssene.go, fermatNum.go, primordial.go
├── cap6/   main.go, isPrime.go, millerTest.go
├── cap7/   main.go, algChinesResto.go, potModular.go
├── cap8/   main.go, ordem_elemento.go
├── cap9/   main.go, teste_lucas_lehmer.go
├── cap10/  main.go, teste_lucas.go, raiz_primitiva.go
└── cap11/  main.go, key.go, rsa.go, pre_encoder.go, post_decoder.go
```

---

## 📖 Referência

COUTINHO, S. C. *Números Inteiros e Criptografia RSA*. Rio de Janeiro: IMPA.

---

Feito por [Gab3M](https://github.com/Gab3M).
