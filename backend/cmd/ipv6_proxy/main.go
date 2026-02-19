package main

import (
	"flag"
	"io"
	"log"
	"net"
	"sync"
	"time"
)

// IPv6 Proxy for connecting to Supabase PostgreSQL over IPv6
// Listens on IPv4 localhost and proxies to an IPv6 host

func main() {
	localAddr := flag.String("local", "127.0.0.1:5433", "Local IPv4 address to listen on")
	remoteHost := flag.String("host", "", "Remote hostname (required)")
	remoteIPv6 := flag.String("ipv6", "", "Remote IPv6 address (required)")
	remotePort := flag.String("port", "5432", "Remote port")
	flag.Parse()

	if *remoteHost == "" || *remoteIPv6 == "" {
		log.Fatal("ERROR: -host and -ipv6 flags are required")
	}

	remoteAddr := net.JoinHostPort(*remoteIPv6, *remotePort)

	log.Printf("Starting IPv6 proxy...")
	log.Printf("Listening on %s (IPv4)", *localAddr)
	log.Printf("Forwarding to %s (%s) (IPv6)", *remoteHost, remoteAddr)

	listener, err := net.Listen("tcp4", *localAddr)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", *localAddr, err)
	}
	defer listener.Close()

	log.Printf("✅ Proxy ready!")
	log.Printf("   Connect using: postgresql://postgres:PASSWORD@%s/postgres", *localAddr)
	log.Printf("   Or set hostaddr: postgresql://postgres:PASSWORD@%s/postgres?host=%s", *localAddr, *remoteHost)

	for {
		clientConn, err := listener.Accept()
		if err != nil {
			log.Printf("❌ Failed to accept connection: %v", err)
			continue
		}

		log.Printf("📥 New connection from %s", clientConn.RemoteAddr())

		go handleConnection(clientConn, remoteAddr)
	}
}

func handleConnection(clientConn net.Conn, remoteAddr string) {
	defer clientConn.Close()

	// Set timeouts
	clientConn.SetDeadline(time.Now().Add(30 * time.Second))

	// Connect to remote IPv6 server
	remoteConn, err := net.DialTimeout("tcp6", remoteAddr, 10*time.Second)
	if err != nil {
		log.Printf("❌ Failed to connect to remote %s: %v", remoteAddr, err)
		return
	}
	defer remoteConn.Close()

	log.Printf("✅ Connected to %s", remoteAddr)

	// Remove deadline after successful connection
	clientConn.SetDeadline(time.Time{})
	remoteConn.SetDeadline(time.Time{})

	// Bidirectional copy with proper error handling
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		written, err := io.Copy(remoteConn, clientConn)
		if err != nil {
			log.Printf("Client→Remote copy error: %v (wrote %d bytes)", err, written)
		}
		remoteConn.(*net.TCPConn).CloseWrite()
	}()

	go func() {
		defer wg.Done()
		written, err := io.Copy(clientConn, remoteConn)
		if err != nil {
			log.Printf("Remote→Client copy error: %v (wrote %d bytes)", err, written)
		}
		clientConn.(*net.TCPConn).CloseWrite()
	}()

	wg.Wait()
	log.Printf("🔌 Connection closed")
}
