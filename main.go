package main

import (
    "fmt"
    "crypto/rand"
    "math/big"
)

const (
    LETRAS = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
    NUMEROS = "0123456789"
    ESPECIAIS = "!@#$%¨&*"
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
    senha, err := geraSenha(32, true, true, true)
    if err != nil {
        panic(err)
    }
    fmt.Printf("Nova senha: %s\n", senha)
}
