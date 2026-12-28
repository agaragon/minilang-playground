# MiniLang Playground

Playground de uma linguagem de programação minúscula. O código é analisado,
compilado para bytecode de pilha e executado em uma máquina virtual.

```
Source ─lexer→ tokens ─parser→ AST ─compiler→ bytecode ─vm→ saída
```

## Estado atual

- [x] Código-fonte (`Source`) e posições
- [x] Lexer
- [x] Parser
- [ ] Compilador
- [ ] VM
- [ ] API HTTP
- [ ] Frontend

## A linguagem

```
// Soma os números de 1 a 5
let i = 1;
let total = 0;

while (i <= 5) {
  total = total + i;
  i = i + 1;
}

print total; // 15
```

### Gramática (EBNF)

`{ x }` significa "zero ou mais vezes", `[ x ]` significa "opcional" e `|`
significa "ou".

```ebnf
program    = { statement } EOF ;

statement  = let | assignment | print | while ;
let        = "let" IDENTIFIER "=" expression ";" ;
assignment = IDENTIFIER "=" expression ";" ;
print      = "print" expression ";" ;
while      = "while" "(" condition ")" block ;
block      = "{" { statement } "}" ;

condition  = expression ( "<" | "<=" | ">" | ">=" | "==" | "!=" ) expression ;

expression = term { ( "+" | "-" ) term } ;
term       = unary { ( "*" | "/" ) unary } ;
unary      = "-" unary | primary ;
primary    = NUMBER | IDENTIFIER | "(" expression ")" ;
```

Regras léxicas, aplicadas pelo lexer:

```ebnf
NUMBER     = digit { digit } [ "." digit { digit } ] ;
IDENTIFIER = ( letter | "_" ) { letter | digit | "_" } ;
```

`letter` é uma letra ASCII. Comentários começam com `//` e vão até o fim da linha.

### Semântica

- Todo valor é um número decimal (`float64`), portanto `5 / 100` é `0.05`.
- `let` declara uma variável e `x = ...` altera uma variável já declarada.
- Declarar o mesmo nome duas vezes no mesmo bloco é erro.
- Uma variável declarada em um bloco só existe dentro dele, e pode ter o mesmo
  nome de uma variável externa.
- Comparações só aparecem na condição do `while`. Não são valores, então
  `let x = 1 < 2;` é erro de sintaxe.

## Backend

Requer Go 1.27 ou mais recente.

```sh
cd backend
go test ./...

# Relatório de cobertura
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

| Pacote | Responsabilidade |
|---|---|
| `internal/lang/source` | Código-fonte válido, posições e trechos |
| `internal/lang/diag` | Erros no programa do usuário |
| `internal/lang/token` | Tipos de token |
| `internal/lang/lexer` | Código-fonte → tokens |
| `internal/lang/ast` | Nós da árvore sintática |
| `internal/lang/parser` | Tokens → AST |

## Decisões de design

- **`Source` valida na construção.** Só existe se for UTF-8 válido e tiver até
  16 KiB. Uma falha aqui é problema da requisição; a partir daqui, qualquer erro
  é do programa do usuário e vira um `Diagnostic`.
- **Todo token carrega sua posição.** Linhas e colunas começam em 1, e colunas
  contam caracteres Unicode, não bytes. O fim de um trecho é exclusivo.
- **Parar no primeiro erro.** Recuperar-se e continuar exige heurísticas e pode
  gerar erros falsos em cascata; para programas curtos, não compensa.
- **Lexer escrito à mão.** Um laço simples torna diretos o controle de posição e
  as mensagens de erro, como tratar `1.2.3` como um único número malformado.
- **Parser de descida recursiva.** Cada regra da gramática é um método. A
  precedência vem da estrutura: `expression` chama `term`, que chama `unary`,
  então `*` agrupa antes de `+`. Cada método sabe o que esperava, o que gera
  mensagens como `expected ';', found 'print'`. Pratt parsing compensaria com
  mais níveis de operadores; aqui são só dois.
- **Limite de aninhamento.** Até 100 parênteses, sinais de menos ou blocos
  abertos ao mesmo tempo. Sem isso, um código com milhares de `(` poderia
  esgotar a pilha, e em Go isso derruba o processo sem chance de recuperação.
- **Comparações fora das expressões.** O `while` funciona sem introduzir um tipo
  booleano nem erros de tipo durante a execução.
