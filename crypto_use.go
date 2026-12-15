package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/des"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/tls"

	"github.com/dgrijalva/jwt-go"
	"golang.org/x/crypto/bcrypt"
)

func strongCrypto() (cipher.AEAD, error) {
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	block, err := aes.NewCipher(key) // @cbom AES-256-GCM
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func weakCrypto(key, data []byte) {
	_, _ = des.NewTripleDESCipher(key)        // @cbom 3DES
	_ = md5.Sum(data)                         // @cbom MD5
	_ = sha1.Sum(data)                        // @cbom SHA-1
	_, _ = rsa.GenerateKey(rand.Reader, 1024) // @cbom RSA-1024
}

func otherCrypto(key []byte) (string, error) {
	_, _ = ecdsa.GenerateKey(elliptic.P256(), rand.Reader) // @cbom ECDSA-P-256
	_ = hmac.New(sha256.New, key)                          // @cbom HMAC-SHA-256
	_, _ = bcrypt.GenerateFromPassword(key, 4)             // @cbom bcrypt
	_ = &tls.Config{MinVersion: tls.VersionTLS10}          // @cbom TLS 1.0
	return jwt.New(jwt.SigningMethodHS256).SignedString(key)
}

var _ = []any{strongCrypto, weakCrypto, otherCrypto}
