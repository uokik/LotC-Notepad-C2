package protocol

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
)

func Encrypt(pubKey *rsa.PublicKey, plaintext []byte) (string, error) {
	aesKey := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, aesKey); err != nil {
		return "", err
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	encryptedPayload := aesGCM.Seal(nonce, nonce, plaintext, nil)

	encryptedAESKey, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pubKey, aesKey, nil)
	if err != nil {
		return "", err
	}

	keyLen := len(encryptedAESKey)
	finalPacket := make([]byte, 2+keyLen+len(encryptedPayload))
	finalPacket[0] = byte(keyLen >> 8)
	finalPacket[1] = byte(keyLen & 0xFF)

	copy(finalPacket[2:], encryptedAESKey)
	copy(finalPacket[2+keyLen:], encryptedPayload)

	return hex.EncodeToString(finalPacket), nil
}

func Decrypt(privKey *rsa.PrivateKey, hexCiphertext string) ([]byte, error) {
	clean := strings.TrimSpace(hexCiphertext)

	data, err := hex.DecodeString(clean)
	if err != nil {
		return nil, err
	}

	if len(data) < 2 {
		return nil, errors.New("packet too short")
	}

	keyLen := (int(data[0]) << 8) | int(data[1])
	if len(data) < 2+keyLen {
		return nil, errors.New("malformed packet structure")
	}

	encryptedAESKey := data[2 : 2+keyLen]
	encryptedPayload := data[2+keyLen:]

	aesKey, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, privKey, encryptedAESKey, nil)
	if err != nil {
		return nil, errors.New("failed to decrypt asymetric layer")
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	NonceSize := aesGCM.NonceSize()
	if len(encryptedPayload) < NonceSize {
		return nil, errors.New("payload too short for nonce")
	}

	nonce := encryptedPayload[:NonceSize]
	actualCiphertext := encryptedPayload[NonceSize:]

	plaintext, err := aesGCM.Open(nil, nonce, actualCiphertext, nil)
	if err != nil {
		return nil, errors.New("failed to decrypt symetric layer (i)")
	}

	return plaintext, nil
}

// func Encode(text string) string {
// 	return hex.EncodeToString([]byte(text))
// }

// func Decode(encoded string) (string, error) {
// 	clean := strings.TrimSpace(encoded)

// 	decoded, err := hex.DecodeString(clean)
// 	if err != nil {
// 		return "", err
// 	}
// 	return string(decoded), nil
// }
