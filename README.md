# Stress Test CLI

Ferramenta de linha de comando (CLI) desenvolvida em Go para a realização de testes de carga em serviços web.

O sistema permite que o usuário especifique a URL de um serviço, o número total de requisições e a quantidade de chamadas simultâneas para o teste. Ao final, um relatório é gerado com as métricas da execução.

## Tecnologias Utilizadas

- **Go**: Linguagem de programação utilizada para o desenvolvimento da CLI.
- **Docker**: Para containerizar a aplicação e facilitar a execução em qualquer ambiente.

## Como Executar

A aplicação foi projetada para ser executada via Docker, garantindo um ambiente consistente e de fácil configuração.

### 1. Construir a Imagem Docker

Primeiro, navegue até o diretório raiz do projeto onde se encontra o `Dockerfile` e execute o seguinte comando para construir a imagem. Recomendamos dar um nome (tag) à imagem para facilitar sua utilização, como `stress-test-app`.

```bash
docker build -t stress-test-app .
```

### 2. Executar os Testes de Carga

Após a imagem ser construída com sucesso, você pode iniciar os testes de carga com o comando `docker run`, passando os parâmetros necessários como flags.

#### Argumentos (Flags)

- `--url`: (Obrigatório) A URL completa do serviço que será testado.
- `--requests`: (Obrigatório) O número total de requisições que a ferramenta deve realizar.
- `--concurrency`: (Obrigatório) O número de chamadas simultâneas que serão feitas.

#### Exemplo de Comando

O comando abaixo executará 1000 requisições para o serviço `http://google.com`, com 10 chamadas sendo feitas simultaneamente.

```bash
docker run stress-test-app --url=http://google.com --requests=1000 --concurrency=10
```

## Exemplo de Saída (Relatório)

Ao final da execução, um relatório semelhante ao exemplo abaixo será exibido no console:

```
--- Relatório do Teste ---
Tempo total gasto na execução: 2.501872334s
Quantidade total de requests realizados: 1000
Quantidade de requests com status HTTP 200: 995
Quantidade de requests com status HTTP diferente de 200:
  HTTP 404: 5
------------------------
```
