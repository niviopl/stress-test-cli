# stress-test-cli

CLI em Go para realizar testes de carga (stress test) em serviços web. Dispara um número total de requisições HTTP contra uma URL, distribuídas entre um número configurável de chamadas simultâneas, e ao final imprime um relatório com o tempo total, o total de requisições e a distribuição dos códigos de status HTTP retornados.

## Parâmetros

| Flag            | Obrigatório | Descrição                                         |
|-----------------|-------------|----------------------------------------------------|
| `--url`         | sim         | URL do serviço a ser testado                        |
| `--requests`    | sim         | Número total de requisições a serem realizadas       |
| `--concurrency` | não (padrão `1`) | Número de chamadas simultâneas                  |

O total de requisições definido em `--requests` é sempre cumprido de forma exata, independentemente de `--concurrency` dividir ou não esse total igualmente entre os workers.

## Executando com Docker (recomendado)

### Build da imagem

```bash
docker build -t stress-test-cli .
```

### Executando o teste

```bash
docker run stress-test-cli --url=http://google.com --requests=1000 --concurrency=10
```

## Executando localmente com Go (sem Docker)

Requer Go 1.21+.

```bash
go run ./cmd/stress-test-cli --url=http://google.com --requests=1000 --concurrency=10   ou
go run ./cmd/stress-test-cli --url=https://httpbin.org/status/200,404,500 --requests=100 --concurrency=10
```

Ou compilando um binário:

```bash
go build -o stress-test-cli ./cmd/stress-test-cli
./stress-test-cli --url=http://google.com --requests=1000 --concurrency=10
```

## Exemplo de saída

```
Relatório de Teste de Carga
===========================
URL:                     http://google.com
Concorrência:            10
Tempo total gasto:       1.959s
Total de requests:       1000
Requests com status 200: 950
Distribuição de outros status HTTP:
  404: 30
  500: 20
```

Caso ocorram falhas de conexão (DNS, timeout, recusa de conexão, etc.) que não resultem em uma resposta HTTP com status, elas são contabilizadas à parte, em uma linha "Erros de conexão/requisição".

## Testes

O motor de teste de carga (`internal/stress`) possui testes unitários que usam `httptest.Server`, sem depender de rede externa:

```bash
go test ./...
```

Os testes cobrem: cumprimento exato de `--requests` mesmo quando não é múltiplo de `--concurrency`, distribuição correta de códigos de status HTTP, `--concurrency` maior que `--requests`, erros de conexão contabilizados separadamente do status HTTP, e validação dos parâmetros.

## Estrutura do projeto

```
cmd/stress-test-cli/   ponto de entrada da CLI (parsing de flags)
internal/stress/       motor de teste de carga (worker pool) e geração do relatório
Dockerfile             build multi-stage da imagem
```

## Detalhes de implementação

- As requisições são distribuídas usando um pool de goroutines (tamanho = `--concurrency`) que consomem um contador atômico compartilhado, garantindo que exatamente `--requests` requisições sejam disparadas no total, mesmo quando esse número não é múltiplo da concorrência.
- Cada worker realiza requisições HTTP `GET` de forma sequencial até o contador se esgotar.
- O corpo de cada resposta é descartado (drenado) antes de fechar a conexão, permitindo reuso de conexões HTTP (keep-alive) e melhor performance sob alta concorrência.
