# Stress Test

Desafio técnico Stress Test do curso Pós Go Expert da FullCycle.

CLI em Go para executar testes de carga HTTP com uma quantidade configurável de requisições e concorrência.

## Requisitos

- Go 1.26 ou superior para executar localmente.
- Docker para construir e executar a imagem.

## Uso com Docker

Primeiro, na raiz do repositório, construa a imagem Docker:

```bash
docker build -t stresstest .
```

Após, execute o teste informando uma URL, o número total de requisições e o limite de chamadas simultâneas:

```bash
docker run --rm stresstest --url=http://google.com --requests=1000 --concurrency=10
```

Os parâmetros também podem ser escritos com espaço entre o nome e o valor:

```bash
docker run --rm stresstest --url https://example.com --requests 100 --concurrency 5
```

## Uso local

```bash
go run ./cmd/stresstest --url=http://localhost:8080 --requests=1000 --concurrency=10
```

## Saída e comportamento

O relatório impresso no console informa o tempo total, o total de requisições concluídas, a quantidade com status HTTP 200, a distribuição dos demais códigos HTTP e eventuais requisições sem resposta HTTP. Os logs de início, fim e de cada requisição são enviados para `stderr`; o relatório é enviado para `stdout`.

O programa distribui exatamente a quantidade definida por `--requests` e nunca mantém mais chamadas simultâneas do que `--concurrency`. Redirecionamentos não são seguidos: a resposta 3xx é contabilizada sem iniciar requisições adicionais. Requisições que não recebem resposta HTTP são contabilizadas separadamente. Cada chamada tem timeout de 30 segundos.

## Estrutura

```text
cmd/stresstest/       Inicialização do executável
internal/cli/         Leitura dos argumentos e apresentação do relatório
internal/usecase/     Execução concorrente e regras do teste
internal/domain/      Modelos de domínio
```

## Testes

```bash
go test ./...
```
