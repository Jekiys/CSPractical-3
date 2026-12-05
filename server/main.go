package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	serverCert, err := tls.LoadX509KeyPair(
		"certs/server.crt",
		"certs/server.key",
	)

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
		Certificates: []tls.Certificate{serverCert},
		ClientCAs:    caCertPool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   tls.VersionTLS12,
	}

	listener, err := tls.Listen("tcp", ":8443", tlsConfig)
	if err != nil {
		log.Fatal(err)
	}

	defer listener.Close()

	fmt.Println("mTLS server started on port 8443")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}

		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	tlsConn := conn.(*tls.Conn)

	if err := tlsConn.Handshake(); err != nil {
		log.Println("TLS handshake failed:", err)
		return
	}

	buffer := make([]byte, 4096)

	n, err := tlsConn.Read(buffer)
	if err != nil {
		log.Println(err)
		return
	}

	message := string(buffer[:n])

	fmt.Println("Received:", message)

	_, err = tlsConn.Write([]byte("[SERVER]: ALERT RECEIVED AND VERIFIED"))
	if err != nil {
		log.Println(err)
	}
}
