package proxy

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"

	"github.com/yourusername/socks5-proxy/internal/config"
)

const (
	version      = 5
	cmdConnect   = 1
	addrTypeIPv4 = 1
	addrTypeFQDN = 3
	addrTypeIPv6 = 4
)

type Proxy struct {
	Config *config.Config
}

func NewProxy(cfg *config.Config) *Proxy {
	return &Proxy{
		Config: cfg,
	}
}

func (p *Proxy) Start() error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", p.Config.ProxyPort))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %v", p.Config.ProxyPort, err)
	}
	defer listener.Close()

	log.Printf("SOCKS5 proxy server started on port %d", p.Config.ProxyPort)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		go p.handleConnection(conn)
	}
}

func (p *Proxy) handleConnection(conn net.Conn) {
	defer conn.Close()

	r := bufio.NewReader(conn)

	// Create an auth handler using the config's ValidateCredentials method
	authHandler := &AuthHandler{
		ValidateCredentials: p.Config.ValidateCredentials,
	}

	// Handle authentication, if authentication fails, close the connection
	if !authHandler.HandleAuth(r, conn) {
		log.Printf("Authentication failed from %s", conn.RemoteAddr())
		return
	}

	// If authentication is successful, handle the SOCKS5 request
	if err := p.handleRequest(r, conn); err != nil {
		log.Printf("Error handling request: %v", err)
	}
}

func (p *Proxy) handleRequest(reader *bufio.Reader, conn net.Conn) error {
	// Read version byte (should be 5 for SOCKS5)
	ver, err := reader.ReadByte()
	if err != nil || ver != version {
		return fmt.Errorf("invalid version: expected 5, got %d", ver)
	}

	// Read the command byte (1 for CONNECT)
	cmd, err := reader.ReadByte()
	if err != nil || cmd != cmdConnect {
		return fmt.Errorf("unsupported command: expected 1 (CONNECT), got %d", cmd)
	}

	// Skip the reserved byte
	if _, err = reader.ReadByte(); err != nil {
		return fmt.Errorf("failed to read reserved byte: %v", err)
	}

	// Read the address type byte (IPv4, FQDN, IPv6)
	addrType, err := reader.ReadByte()
	if err != nil {
		return fmt.Errorf("failed to read address type: %v", err)
	}

	var destAddr string
	switch addrType {
	case addrTypeIPv4:
		// Read IPv4 address (4 bytes)
		ip := make([]byte, 4)
		if _, err = io.ReadFull(reader, ip); err != nil {
			return fmt.Errorf("failed to read IPv4 address: %v", err)
		}
		destAddr = net.IP(ip).String()

	case addrTypeFQDN:
		// Read FQDN length and FQDN itself
		destLen, err := reader.ReadByte()
		if err != nil {
			return fmt.Errorf("failed to read FQDN length: %v", err)
		}
		dest := make([]byte, destLen)
		if _, err = io.ReadFull(reader, dest); err != nil {
			return fmt.Errorf("failed to read FQDN: %v", err)
		}
		destAddr = string(dest)

	case addrTypeIPv6:
		// Read IPv6 address (16 bytes)
		ip := make([]byte, 16)
		if _, err = io.ReadFull(reader, ip); err != nil {
			return fmt.Errorf("failed to read IPv6 address: %v", err)
		}
		destAddr = fmt.Sprintf("[%s]", net.IP(ip))

	default:
		return fmt.Errorf("unsupported address type: %d", addrType)
	}

	// Read the port (2 bytes)
	portBytes := make([]byte, 2)
	if _, err = io.ReadFull(reader, portBytes); err != nil {
		return fmt.Errorf("failed to read port: %v", err)
	}
	port := binary.BigEndian.Uint16(portBytes)

	dest := fmt.Sprintf("%s:%d", destAddr, port)
	log.Printf("SOCKS5 CONNECT to %s", dest)

	// Connect to the destination server
	destConn, err := net.Dial("tcp", dest)
	if err != nil {
		log.Printf("Failed to connect to %s: %v", dest, err)
		sendReply(conn, 4) // Reply with Host unreachable
		return fmt.Errorf("failed to connect to %s: %v", dest, err)
	}
	defer destConn.Close()

	// Send success response (version, success code, reserved byte, address type, address, port)
	if err := sendReply(conn, 0); err != nil {
		return fmt.Errorf("failed to send success reply: %v", err)
	}

	// Proxy the data between the client and destination
	go io.Copy(destConn, reader)     // Copy from client to destination
	_, err = io.Copy(conn, destConn) // Copy from destination to client

	return err
}

func sendReply(conn net.Conn, replyCode byte) error {
	// Send a reply back to the client (version, reply code, reserved, address type, address, port)
	_, err := conn.Write([]byte{
		version,      // SOCKS version 5
		replyCode,    // Reply code (0 for success, 4 for failure)
		0,            // Reserved byte
		addrTypeIPv4, // Address type (IPv4)
		0, 0, 0, 0,   // Address (0.0.0.0 for error cases)
		0, 0, // Port (0 for error cases)
	})
	return err
}
