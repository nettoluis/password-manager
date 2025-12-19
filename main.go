package main

import (
    "fmt"
    "math/rand"
    "time"
)

const (
    LETRAS = "abcdefcghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
    NUMEROS = "0123456789"
    ESPECIAIS = "!@#$%¨&*"
)

func init() {
    rand.Seed(time.Now().UnixNano())
}

func geraSenha(tamanho int, usaLetras, usaEspeciais, usaNumeros bool) string {
    senha := make([]byte, tamanho)
    for i := range(senha) {
        if usaLetras {
            senha[i] = LETRAS[rand.Intn(len(LETRAS))]
        } else if usaEspeciais {
            senha[i] = ESPECIAIS[rand.Intn(len(ESPECIAIS))]
        } else if usaNumeros {
            senha[i] = NUMEROS[rand.Intn(len(NUMEROS))]
        }
    }

    return string(senha)
}

func main() {
    senha := geraSenha(16, true, true, true)
    fmt.Println(senha)
    senha = geraSenha(16, true, false, true)
    fmt.Println(senha)
    senha = geraSenha(16, true, true, false)
    fmt.Println(senha)
    senha = geraSenha(16, false, true, false)
    fmt.Println(senha)
}
