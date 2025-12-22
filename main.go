package main

import (
    "bufio"
    "os"
    "fmt"
    "crypto/rand"
    "math/big"
)

const (
    LETRAS = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
    NUMEROS = "0123456789"
    ESPECIAIS = "!@#$%&"
    ARQUIVO_DB = "senhas.bin"
)


func geraSenha(tamanho int, usaLetras, usaEspeciais, usaNumeros bool) (string, error) {
    caracteres := "" 

    if usaLetras {
        caracteres += LETRAS
    }

    if usaEspeciais {
        caracteres += ESPECIAIS
    }

    if usaNumeros {
        caracteres += NUMEROS
    }

    if caracteres == "" {
        return "", fmt.Errorf("Nenhum conjunto selecionado!")
    }

    senha := make([]byte, tamanho)
    n := big.NewInt(int64(len(caracteres)))

    for i := range(senha) {
        num, err := rand.Int(rand.Reader, n)
        if err != nil {
            return "", err
        }

        senha[i] = caracteres[num.Int64()]
    }

    return string(senha), nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("=== Password Manager em Go ===")
	fmt.Print("Digite a Senha Mestra para abrir o cofre: ")
	scanner.Scan()
	masterPass := scanner.Text()

	credenciais, err := LerDescriptografar(ARQUIVO_DB, masterPass)
	if err != nil {
		fmt.Println("ERRO CRÍTICO:", err)
		return
	}
	fmt.Printf("Sucesso! %d senhas carregadas.\n", len(credenciais))

	for {
		fmt.Println("\n1. Listar Senhas")
		fmt.Println("2. Adicionar Nova Senha")
		fmt.Println("3. Sair")
		fmt.Print("Escolha: ")
		scanner.Scan()
		opcao := scanner.Text()

		switch opcao {
		case "1":
			fmt.Println("\n--- Seus Dados ---")
			for i, c := range credenciais {
				fmt.Printf("[%d] Serviço: %s | Usuário: %s | Senha: %s\n", i+1, c.Servico, c.Usuario, c.Senha)
			}
		case "2":
			fmt.Print("Nome do Serviço (ex: GitHub): ")
			scanner.Scan()
			servico := scanner.Text()

			fmt.Print("Usuário: ")
			scanner.Scan()
			usuario := scanner.Text()

			novaSenha, _ := geraSenha(32, true, true, true)
			fmt.Printf("Senha gerada automaticamente: %s\n", novaSenha)

			novaCredencial := Credencial{Servico: servico, Usuario: usuario, Senha: novaSenha}
			credenciais = append(credenciais, novaCredencial)

			err := criptografarSalvar(ARQUIVO_DB, credenciais, masterPass)
			if err != nil {
				fmt.Println("Erro ao salvar:", err)
			} else {
				fmt.Println(">> Salvo com segurança!")
			}

		case "3":
			fmt.Println("Saindo...")
			return
		default:
			fmt.Println("Opção inválida")
		}
	}
}
