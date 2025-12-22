# Gerenciador de Senhas em Go

Este é um aplicativo de linha de comando (CLI) para gerenciamento seguro de credenciais. O projeto utiliza criptografia de ponta a ponta para armazenar dados localmente em um arquivo binário.

## Funcionalidades

* Derivação de chave segura utilizando Argon2id.
* Criptografia autenticada com AES-GCM (256 bits).
* Gerador de senhas aleatórias utilizando `crypto/rand`.
* Persistência de dados em arquivo binário (`senhas.bin`).

## Requisitos

* Go 1.24.0 ou superior.
* Dependências externas: `golang.org/x/crypto`.

## Estrutura do Projeto

* `main.go`: Contém a interface de usuário via terminal e a lógica do gerador de senhas.
* `crypto.go`: Implementa as funções de derivação de chave, criptografia, descriptografia e manipulação de arquivos.
* `go.mod` / `go.sum`: Definições de módulos e integridade de dependências.
* `.gitignore`: Configurado para ignorar arquivos `.bin` gerados pelo programa.

## Segurança

O sistema adota os seguintes parâmetros técnicos:

* **Salt**: 16 bytes gerados aleatoriamente para cada salvamento.
* **Argon2id**: Configurado com 1 iteração, 64MB de memória e 4 threads para derivação da chave mestra.
* **Nonce**: 12 bytes gerados via CSPRNG para cada operação de cifragem AES-GCM.
* **Armazenamento**: O arquivo final é composto pela concatenação do Salt + Nonce + Texto Criptografado.

## Como Instalar e Executar

1. Certifique-se de que o Go está instalado em seu sistema.
2. Clone o repositório ou baixe os arquivos.
3. Instale as dependências:
```bash
go mod tidy

```
4. Execute a aplicação:
```bash
go run main.go crypto.go

```
## Uso
1. Ao iniciar, o programa solicitará uma "Senha Mestra". Esta senha é a única forma de acessar seus dados. Se perdê-la, os dados não poderão ser recuperados.
2. **Listar Senhas**: Exibe todas as credenciais descriptografadas na memória.
3. **Adicionar Nova Senha**: Solicita o nome do serviço e o usuário, gerando automaticamente uma senha forte de 32 caracteres contendo letras, números e símbolos.
4. **Sair**: Encerra a execução do programa.

## Observações

O arquivo de banco de dados `senhas.bin` é criado automaticamente no diretório de execução na primeira vez que uma senha for salva.
