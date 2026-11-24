package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"time"
)

const certDir = "task4_tls/certs/"

func writePEM(path, blockType string, bytes []byte, mode os.FileMode) {
	data := pem.EncodeToMemory(&pem.Block{Type: blockType, Bytes: bytes})

	if err := os.WriteFile(certDir+path, data, mode); err != nil {
		panic(err)
	}
}

func writePrivateKey(path string, key ed25519.PrivateKey) {
	bytes, err := x509.MarshalPKCS8PrivateKey(key)

	if err != nil {
		panic(err)
	}

	writePEM(path, "PRIVATE KEY", bytes, 0600)
}

func newSerial() *big.Int {
	limit := new(big.Int).Lsh(big.NewInt(1), 128)
	n, err := rand.Int(rand.Reader, limit)

	if err != nil {
		panic(err)
	}

	return n.Add(n, big.NewInt(1))
}

func main() {
	if err := os.MkdirAll(certDir, 0700); err != nil {
		panic(err)
	}

	caPub, caPriv, err := ed25519.GenerateKey(rand.Reader)

	if err != nil {
		panic(err)
	}

	caTemplate := &x509.Certificate{
		SerialNumber:          newSerial(),
		Subject:               pkix.Name{CommonName: "Lab10 Test CA (Ed25519)"},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}
	caCertBytes, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, caPub, caPriv)

	if err != nil {
		panic(err)
	}

	writePEM("ca.pem", "CERTIFICATE", caCertBytes, 0644)

	caCert, err := x509.ParseCertificate(caCertBytes)

	if err != nil {
		panic(err)
	}

	serverPub, serverPriv, err := ed25519.GenerateKey(rand.Reader)

	if err != nil {
		panic(err)
	}

	serverTemplate := &x509.Certificate{
		SerialNumber: newSerial(),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	serverCertBytes, err := x509.CreateCertificate(rand.Reader, serverTemplate, caCert, serverPub, caPriv)

	if err != nil {
		panic(err)
	}

	writePEM("server.pem", "CERTIFICATE", serverCertBytes, 0644)
	writePrivateKey("server.key", serverPriv)

	clientPub, clientPriv, err := ed25519.GenerateKey(rand.Reader)

	if err != nil {
		panic(err)
	}

	clientTemplate := &x509.Certificate{
		SerialNumber: newSerial(),
		Subject:      pkix.Name{CommonName: "lab10-client"},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	clientCertBytes, err := x509.CreateCertificate(rand.Reader, clientTemplate, caCert, clientPub, caPriv)

	if err != nil {
		panic(err)
	}

	writePEM("client.pem", "CERTIFICATE", clientCertBytes, 0644)
	writePrivateKey("client.key", clientPriv)

	fmt.Println("Ed25519-сертификаты сгенерированы в task4_tls/certs/: ca.pem, server.pem+key, client.pem+key")
}
