# Desafio Multithreading (Go)

Programa em Go que faz **duas requisições simultâneas** para consultar um CEP e usa **a resposta mais rápida** entre:

- BrasilAPI: `https://brasilapi.com.br/api/cep/v1/{cep}`
- ViaCEP: `http://viacep.com.br/ws/{cep}/json/`

Regras:

- Aceita a API que responder primeiro e **cancela** a outra.
- Exibe no terminal o endereço retornado e **qual API venceu**.
- Timeout total de **1 segundo**. Se estourar, exibe erro de timeout.

## Como executar

Pré-requisito: Go instalado.

Na raiz do projeto:

```bash
go run . 01153000
```

Também funciona com CEP com hífen (o programa remove os caracteres não numéricos):

```bash
go run . 01153-000
```

## Saída esperada (exemplo)

- API vencedora: BrasilAPI (ou ViaCEP)
- CEP, logradouro, bairro, cidade/UF e complemento (se existir)
