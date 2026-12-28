# MiniLang Playground

[![CI](https://github.com/agaragon/minilang-playground/actions/workflows/ci.yml/badge.svg)](https://github.com/agaragon/minilang-playground/actions/workflows/ci.yml)

Playground de uma linguagem de programação minúscula. O código é analisado,
compilado para bytecode de pilha e executado em uma máquina virtual, e o
resultado de cada fase pode ser inspecionado no navegador.

```
Source ─lexer→ tokens ─parser→ AST ─compiler→ bytecode ─vm→ saída
```

Backend em Go, só com a biblioteca padrão. Frontend em React e TypeScript, com
CodeMirror. O lexer e o parser foram escritos à mão.

## Como rodar

### Com Docker

```sh
docker build -t minilang .
docker run --rm -p 8080:8080 minilang
```

Abra <http://localhost:8080>. Um único contêiner serve o frontend e a API.

### Sem Docker

Requer Go 1.27+ e Node 22.22.2+. Em dois terminais:

```sh
cd backend
go run ./cmd/server     # API em http://localhost:8080
```

```sh
cd frontend
npm ci
npm run dev             # http://localhost:5173, com /api redirecionado para a 8080
```

| Variável do servidor | Padrão | Uso |
|---|---|---|
| `PORT` | `8080` | Porta HTTP |
| `STATIC_DIR` | vazio | Pasta do frontend compilado; vazio serve só a API |

## Testes e cobertura

```sh
cd backend
go test -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out                  # resumo
go tool cover -html=coverage.out                  # relatório navegável
go test -fuzz FuzzRun -fuzztime 30s ./internal/playground
```

```sh
cd frontend
npm test
npm run coverage
```

Cobertura atual: 94% no backend e 98% das linhas no frontend. O CI imprime os
dois relatórios a cada push.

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

## API

| Rota | Uso |
|---|---|
| `POST /api/v1/executions` | Compila e executa um programa |
| `GET /api/v1/health` | Health check |

### Executar um programa

```sh
curl http://localhost:8080/api/v1/executions \
  -H 'Content-Type: application/json' \
  -d '{"source": "let a = 2;\nprint a * 3;"}'
```

```json
{
  "status": "completed",
  "output": ["6"],
  "variables": [{ "name": "a", "value": 2 }],
  "stats": { "tokens": 11, "instructions": 7, "steps": 7 },
  "diagnostic": null
}
```

Para receber também o resultado das fases, peça em `include`:

```json
{ "source": "print 2 + 3;", "include": ["tokens", "ast", "bytecode"] }
```

- `tokens`: `kind`, `lexeme` e `span`.
- `ast`: nós com `type`, `label` (nome, operador ou número), `span` e `children`.
- `bytecode`: `op`, `operand`, `detail` (a que o operando se refere) e `span`.

Uma fase que o programa não alcançou fica ausente da resposta.

### Erro no programa do usuário: HTTP 200

A API cumpriu seu papel, que é analisar o programa. A saída anterior ao erro é
mantida.

```json
{
  "status": "failed",
  "output": [],
  "variables": [{ "name": "a", "value": 1 }],
  "stats": { "tokens": 11, "instructions": 7, "steps": 5 },
  "diagnostic": {
    "phase": "runtime",
    "code": "division_by_zero",
    "message": "division by zero",
    "span": { "start": { "line": 2, "column": 7 }, "end": { "line": 2, "column": 12 } }
  }
}
```

| `phase` | `code` |
|---|---|
| `lexer` | `unexpected_character`, `malformed_number` |
| `parser` | `unexpected_token`, `number_out_of_range`, `nesting_too_deep`, `statement_too_long` |
| `compiler` | `undeclared_variable`, `duplicate_variable` |
| `runtime` | `division_by_zero`, `number_overflow`, `instruction_limit_exceeded`, `output_limit_exceeded`, `stack_overflow` |

### Erro na requisição ou no serviço: HTTP 4xx ou 5xx

```json
{ "error": { "code": "invalid_request", "message": "field \"source\" is required" } }
```

| Status | `code` |
|---|---|
| 400 | `invalid_json`, `invalid_request`, `unreadable_body` |
| 404 | `not_found` |
| 405 | `method_not_allowed` |
| 413 | `source_too_large` |
| 415 | `unsupported_media_type` |
| 500 | `internal_error` |

## Arquitetura

```
cmd/server            configuração e ciclo de vida do servidor
  └─ httpapi          transporte: JSON, rotas e códigos HTTP
      └─ playground   serviço: encadeia as fases e aplica os limites
          └─ lang     núcleo da linguagem; não conhece HTTP
```

| Pacote em `internal/lang` | Responsabilidade |
|---|---|
| `source` | Código-fonte válido, posições e trechos |
| `diag` | Erros no programa do usuário |
| `token`, `lexer` | Código-fonte → tokens |
| `ast`, `parser` | Tokens → AST |
| `bytecode`, `compiler` | AST → bytecode, com a resolução de variáveis |
| `vm` | Bytecode → execução |

Cada fase é uma função sem efeitos externos, testada isoladamente. O domínio é
feito de objetos de valor: não há entidades, porque nada tem identidade nem
muda ao longo do tempo.

## Decisões de design

### Modelagem da API

O recurso é a **execução**: um `POST` compila e executa. Separar as duas ações
exigiria guardar o bytecode no servidor ou aceitá-lo do cliente, e aceitar
bytecode externo obrigaria a VM a validá-lo.

Os resultados das fases são opcionais (`include`), porque podem ser muito
maiores que a saída. O frontend pede todos, já que mostra todos.

### Técnica de parsing

**Descida recursiva.** Cada regra da gramática é um método. A precedência vem da
estrutura: `expression` chama `term`, que chama `unary`, então `*` agrupa antes
de `+`. Cada método sabe o que esperava, o que gera mensagens como
`expected ';', found 'print'`. Pratt parsing compensaria com mais níveis de
operadores; aqui são só dois.

### Bytecode em vez de interpretar a AST

O custo é uma fase a mais. Em troca:

- a VM é um único laço, então limitar a execução é contar instruções;
- a execução não usa recursão, então não esgota a pilha do Go;
- o programa compilado pode ser inspecionado;
- o compilador é testado sem executar nada, e a VM sem código-fonte.

Para uma linguagem deste tamanho, interpretar a AST seria mais curto.

### Segurança e limites

A linguagem não tem acesso a arquivos, rede ou relógio. O risco é o consumo de
recursos:

| Risco | Limite |
|---|---|
| Laço infinito | 100.000 instruções por execução |
| Saída sem fim | 1.000 valores impressos |
| Pilha da VM | 256 valores |
| Recursão no parser | 100 parênteses, sinais de menos ou blocos abertos |
| Árvore profunda demais | 1.000 operadores aritméticos por comando |
| Código grande demais | 16 KiB |
| Conexões lentas | Tempo máximo de leitura e escrita no servidor |

O limite do parser é essencial: em Go, esgotar a pilha derruba o processo sem
chance de recuperação. Os limites contam instruções, e não tempo, para que o
mesmo programa sempre dê o mesmo resultado.

Não há limite de requisições por cliente. Em produção, isso caberia ao proxy.

### Representação de erros

O serviço **para no primeiro erro**. Reportar vários exige que o parser se
recupere, por exemplo pulando até o próximo `;`, com heurísticas que podem gerar
erros falsos em cascata. Para programas curtos, não compensa.

Todo token, nó e instrução carrega o trecho de origem, e por isso até um erro de
execução aponta linha e coluna. Elas começam em 1 e contam caracteres Unicode; o
fim do trecho é exclusivo.

### Estado

O serviço é **totalmente sem estado**: qualquer réplica atende qualquer
requisição, sem banco de dados. O link compartilhável leva o código no fragmento
da URL (`#code=...`), que o navegador não envia ao servidor. O preço são links
longos. Links curtos exigiriam armazenamento, expiração e moderação.

### Comparações só na condição do `while`

Assim o laço funciona sem um tipo booleano nem erros de tipo durante a execução.

## Fora do escopo

`if/else`, funções, booleanos, otimizações, execução passo a passo e múltiplos
erros por vez, todos opcionais no desafio. `if/else` seria o próximo passo mais
barato, pois usaria as instruções de salto que o `while` já tem.
