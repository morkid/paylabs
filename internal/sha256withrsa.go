package internal

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
)

func SHA256WithRSA(privateKey, input string) (output string, err error) {
	var key *rsa.PrivateKey
	var block *pem.Block
	var parsedKey any
	block, _ = pem.Decode([]byte(privateKey))
	parsedKey, err = x509.ParsePKCS8PrivateKey(block.Bytes)

	if err == nil {
		var ok bool
		err = errors.New("invalid rsa key")
		key, ok = parsedKey.(*rsa.PrivateKey)
		if ok {
			err = nil
		}
	}

	if err == nil {
		hashed := sha256.Sum256([]byte(input))
		var signature []byte
		signature, err = rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, hashed[:])
		if err == nil {
			output = base64.RawStdEncoding.EncodeToString(signature)
		}
	}

	return
}
