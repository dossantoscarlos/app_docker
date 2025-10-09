package entities

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

type Password string

func (p Password) GenerateHMAC(secret, message string) string {
	// Cria um HMAC usando SHA256 e a chave secreta
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(message))

	// Retorna em hexadecimal
	return hex.EncodeToString(h.Sum(nil))
}

// Verifica se a assinatura recebida bate com a gerada
func (p Password) VerifyHMAC(secret, message, receivedSig string) bool {
	expectedSig := p.GenerateHMAC(secret, message)
	return hmac.Equal([]byte(expectedSig), []byte(receivedSig))
}
