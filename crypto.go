package main

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "encoding/json"
    "errors"
    "os"
    "golang.org/x/crypto/argon2"
)

type Credencial struct {
    Servico string `json:"servico"`
    Usuario string `json:"usuario"`
    Senha   string `json:"senha"`
}

const (
    saltSize = 16
    timeCost = 1
    memCost = 64 * 1024
    threads = 4
    keyLen = 32
)

func derivaKey(password, salt []byte) []byte {
    return argon2.IDKey(password, salt, timeCost, memCost, threads, keyLen)
}

func criptografarSalvar(filename string, dados []Credencial, senhaMestra string) (error) {
    salt := make([]byte, saltSize)
    if _, err := rand.Read(salt); err != nil {
        return err
    }

    key := derivaKey([]byte(senhaMestra), salt)

    block, err := aes.NewCipher(key)
    if err != nil {
        return err
    }

    aesGCM, err := cipher.NewGCM(block)
    if err != nil {
        return err
    }

    nonce := make([]byte, aesGCM.NonceSize())
    if _, err := rand.Read(nonce); err != nil {
        return err
    }

    jsonData, err := json.Marshal(dados)
    if err != nil {
        return err
    }

    textoCriptografado := aesGCM.Seal(nil, nonce, jsonData, nil)

    arquivoFinal := append(salt, nonce...)
	arquivoFinal = append(arquivoFinal, textoCriptografado...)

    return os.WriteFile(filename, arquivoFinal, 0600)
}

func LerDescriptografar(filename string, senhaMestra string) ([]Credencial, error) {
	dados, err := os.ReadFile(filename)
	if os.IsNotExist(err) {
		return []Credencial{}, nil
	}
	if err != nil {
		return nil, err
	}

	if len(dados) < saltSize+12 {
		return nil, errors.New("Arquivo corrompido ou inválido")
	}

	salt := dados[:saltSize]
	nonce := dados[saltSize : saltSize+12]
	textoCriptografado := dados[saltSize+12:]

	key := derivaKey([]byte(senhaMestra), salt)

	block, err := aes.NewCipher(key)
	if err != nil {
            return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	textoPlano, err := aesGCM.Open(nil, nonce, textoCriptografado, nil)
	if err != nil {
		return nil, errors.New("Senha mestra incorreta ou arquivo adulterado")
	}

	var lista []Credencial
	err = json.Unmarshal(textoPlano, &lista)
	return lista, err
}
