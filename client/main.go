package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"os"
)

func main() {
	clientCert, err := tls.LoadX509KeyPair("certs/client.crt", "certs/client.key")

	if err != nil {
		log.Fatal(err)
	}

	caCert, err := os.ReadFile("certs/ca.crt")

	if err != nil {
		log.Fatal(err)
	}

	caCertPool := x509.NewCertPool()

	if !caCertPool.AppendCertsFromPEM(caCert) {
		log.Fatal("Failed to load CA certificate")
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{clientCert},
		RootCAs:      caCertPool,
		ServerName:   "localhost",
		MinVersion:   tls.VersionTLS12,
	}

	conn, err := tls.Dial("tcp", "localhost:8443", tlsConfig)

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	message := "КРИТИЧНА ПОМИЛКА: Перевищено час очікування підключення до бази даних на вузлі node-04"

	_, err = conn.Write([]byte(message))

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Sent:", message)

	buffer := make([]byte, 4096)

	n, err := conn.Read(buffer)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(buffer[:n]))
}
