package genkeys

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
)
func main() {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)	
	if err != nil {
		panic(err)
	}
	privateKeyFile, err := os.Create("keys/private_key.pem")
	if err != nil {
		panic(err)
	}
	defer privateKeyFile.Close()
	privateBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privateBlock := pem.Block {
		Type: "RSA PRIVATE KEY",
		Bytes: privateBytes,
	}
	if err := pem.Encode(privateKeyFile, &privateBlock); err != nil {
		panic(err)
	}
	privateKeyFile.Close()

	publicKeyFile, err := os.Create("keys/public.pem")
	publicKey:= &privateKey.PublicKey
	publicBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		panic(err)
	}
	publicblock := pem.Block {
		Type: "RSA PUBLIC KEY",
		Bytes: publicBytes,
	}
	if err := pem.Encode(publicKeyFile, &publicblock); err != nil {
		panic(err)
	}

}
