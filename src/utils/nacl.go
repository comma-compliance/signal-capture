package utils

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"golang.org/x/crypto/nacl/box"
)

type EncryptedPayload struct {
	Ciphertext      string `json:"ciphertext"`
	Nonce           string `json:"nonce"`
	SignalPublicKey string `json:"signalPublicKey"`
}

// EncryptMessage encrypts a message using NaCl box
func EncryptMessage(message interface{}, signalPrivateKeyB64, signalPublicKeyB64, appPublicKeyB64 string) (*EncryptedPayload, error) {
	msgBytes, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}

	signalPrivKey, err := decodeKey("signal private key", signalPrivateKeyB64)
	if err != nil {
		return nil, err
	}
	signalPubKey, err := decodeKey("signal public key", signalPublicKeyB64)
	if err != nil {
		return nil, err
	}
	appPubKey, err := decodeKey("app public key", appPublicKeyB64)
	if err != nil {
		return nil, err
	}

	var nonce [24]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, err
	}

	ciphertext := box.Seal(nil, msgBytes, &nonce, appPubKey, signalPrivKey)

	return &EncryptedPayload{
		Ciphertext:      base64.StdEncoding.EncodeToString(ciphertext),
		Nonce:           base64.StdEncoding.EncodeToString(nonce[:]),
		SignalPublicKey: base64.StdEncoding.EncodeToString(signalPubKey[:]),
	}, nil
}

// DecryptMessage decrypts a message using NaCl box
func DecryptMessage(payload EncryptedPayload, signalPrivateKeyB64, appPublicKeyB64 string) (map[string]interface{}, error) {
	// Decode base64 fields
	cipherBytes, err := base64.StdEncoding.DecodeString(payload.Ciphertext)
	if err != nil {
		return nil, err
	}

	nonceBytes, err := base64.StdEncoding.DecodeString(payload.Nonce)
	if err != nil {
		return nil, err
	}
	if len(nonceBytes) != 24 {
		return nil, fmt.Errorf("nonce must be 24 bytes, got %d", len(nonceBytes))
	}
	var nonce [24]byte
	copy(nonce[:], nonceBytes)

	appPubKey, err := decodeKey("app public key", appPublicKeyB64)
	if err != nil {
		return nil, err
	}
	signalPrivKey, err := decodeKey("signal private key", signalPrivateKeyB64)
	if err != nil {
		return nil, err
	}

	// Decrypt using NaCl box
	decrypted, ok := box.Open(nil, cipherBytes, &nonce, appPubKey, signalPrivKey)
	if !ok {
		return nil, errors.New("failed to decrypt message")
	}

	// Unmarshal decrypted JSON
	var result map[string]interface{}
	err = json.Unmarshal(decrypted, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// decodeKey decodes a base64 NaCl key and refuses any length other than 32
// bytes. Copying a short or empty key into a fixed array leaves zero bytes,
// and a payload sealed with an all-zero key can be opened by anyone.
func decodeKey(name, b64 string) (*[32]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, fmt.Errorf("%s is not valid base64: %w", name, err)
	}
	if len(raw) != 32 {
		return nil, fmt.Errorf("%s must be 32 bytes, got %d", name, len(raw))
	}
	var key [32]byte
	copy(key[:], raw)
	return &key, nil
}
