package encrypt

import (
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
	"log"

	"golang.org/x/crypto/chacha20poly1305"
)

const (
	KeySize   = chacha20poly1305.KeySize   // 32 bytes
	NonceSize = chacha20poly1305.NonceSize // 12 bytes; nonce - Number Used Once
	Overhead  = chacha20poly1305.Overhead  // 16 bytes (auth tag)
)

type Session struct {
	aead cipher.AEAD
}

func NewSession(key [KeySize]byte) (*Session, error) {
	// создаем слайс из списка, т.к. New() работает только со слайсами; слайсы почти не отличаются от списка
	aead, err := chacha20poly1305.New(key[:])
	if err != nil {
		log.Fatalln("failed to start session: ", err)
	}
	return &Session{aead: aead}, nil
}

func (s *Session) Seal(plaintext []byte) ([]byte, error) {
	nonce := make([]byte, NonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to seal. random nonce: %w", err)
	}
	ciphertext := s.aead.Seal(nonce, nonce, plaintext, nil) // dst=nonce → prepends nonce
	return ciphertext, nil
}

func (s *Session) Open(packet []byte) ([]byte, error) {
	if len(packet) < NonceSize+Overhead {
		return nil, fmt.Errorf("packet is less than Nonce+Overhead; size = %d", len(packet))
	}
	nonce, ciphertext := packet[:NonceSize], packet[NonceSize:]
	plaintext, err := s.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("error decrypting ciphertext: %w", err)
	}
	return plaintext, nil
}

/*
func oldEncrypt(plaintext, key []byte) (nonce, ciphertext []byte, err error) {
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, nil, err
	}

	nonce = make([]byte, chacha20poly1305.NonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}

	ciphertext = aead.Seal(nil, nonce, plaintext, nil)
	return nonce, ciphertext, nil
}

func oldDecrypt(nonce, ciphertext, key []byte) (plaintext []byte, err error) {
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}

	plaintext, err = aead.Open(nil, nonce, ciphertext, nil)
	return plaintext, err
}

func main() {
	key := []byte("ByteKeyForMe")
	plaintext := []byte("Hi, this is encrypted")

	nonce, ciphertext, err := oldEncrypt(plaintext, key)
	if err != nil {
		log.Fatalf("Error encrypting: %v", err)
	}

	fmt.Printf("Ciphertext: %x\n", ciphertext)
	fmt.Printf("Nonce: %x\n", nonce)

	decryptedText, err := oldDecrypt(nonce, ciphertext, key)
	if err != nil {
		log.Fatalf("Error decrypting: %v", err)
	}

	fmt.Printf("Decrypted Text: %s\n", decryptedText)
}
*/
