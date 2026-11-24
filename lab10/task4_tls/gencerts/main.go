package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"log"
	"math/big"
	"net"
	"os"
	"time"
)

const certDir = "task4_tls/certs/"

func main() {
	if err := os.MkdirAll(certDir, 0700); err != nil {
		log.Fatal(err)
	}

	caCert, caKey := createCA()

	server := newCertificate("localhost")
	server.DNSNames = []string{"localhost"}
	server.IPAddresses = []net.IP{net.ParseIP("127.0.0.1")}
	server.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}

	issueCertificate("server", server, caCert, caKey)

	client := newCertificate("lab10-client")
	client.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}

	issueCertificate("client", client, caCert, caKey)

	fmt.Println("Сертификаты и ключи сохранены в", certDir)
}

func createCA() (*x509.Certificate, ed25519.PrivateKey) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)

	if err != nil {
		log.Fatal(err)
	}

	template := newCertificate("Lab10 Test CA (Ed25519)")
	template.IsCA = true
	template.BasicConstraintsValid = true
	template.KeyUsage |= x509.KeyUsageCertSign

	certBytes, err := x509.CreateCertificate(rand.Reader, template, template, publicKey, privateKey)

	if err != nil {
		log.Fatal(err)
	}

	cert, err := x509.ParseCertificate(certBytes)

	if err != nil {
		log.Fatal(err)
	}

	writePEM("ca.pem", "CERTIFICATE", certBytes, 0644)

	return cert, privateKey
}

func issueCertificate(name string, template, caCert *x509.Certificate, caKey ed25519.PrivateKey) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)

	if err != nil {
		log.Fatal(err)
	}

	certBytes, err := x509.CreateCertificate(rand.Reader, template, caCert, publicKey, caKey)

	if err != nil {
		log.Fatal(err)
	}

	keyBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)

	if err != nil {
		log.Fatal(err)
	}

	writePEM(name+".pem", "CERTIFICATE", certBytes, 0644)
	writePEM(name+".key", "PRIVATE KEY", keyBytes, 0600)
}

func newCertificate(name string) *x509.Certificate {
	limit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, limit)

	if err != nil {
		log.Fatal(err)
	}

	now := time.Now()

	return &x509.Certificate{
		SerialNumber: serial.Add(serial, big.NewInt(1)),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    now,
		NotAfter:     now.Add(10 * 365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
}

func writePEM(name, blockType string, data []byte, mode os.FileMode) {
	encoded := pem.EncodeToMemory(&pem.Block{Type: blockType, Bytes: data})

	if err := os.WriteFile(certDir+name, encoded, mode); err != nil {
		log.Fatal(err)
	}
}
