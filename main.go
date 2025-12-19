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
    caracteres := "" 
    senha := make([]byte, tamanho)

    switch {
        case usaLetras == true:
            caracteres += LETRAS
        case usaEspeciais == true:
            caracteres += ESPECIAIS
        case usaNumeros == true:
            caracteres += NUMEROS
    }

    for i := range(senha) {
        senha[i] = caracteres[rand.Intn(len(caracteres))]
    }

    return string(senha)
}

func main() {
    senha := geraSenha(16, true, false, false)
    fmt.Println(senha)
}
