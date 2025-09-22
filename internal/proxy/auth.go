package proxy

import (
	"bufio"
	"io"
)

const (
	authMethodNoAuth       = 0
	authMethodUserPass     = 2
	authMethodNoAcceptable = 0xFF
)

type AuthHandler struct {
	ValidateCredentials func(user, pass string) bool
}

func (a *AuthHandler) HandleAuth(reader *bufio.Reader, writer io.Writer) bool {
	// Read the version byte (should be 5 for SOCKS5)
	ver, err := reader.ReadByte()
	if err != nil || ver != 5 {
		return false
	}

	// Read the number of authentication methods
	nMethods, err := reader.ReadByte()
	if err != nil {
		return false
	}

	// Read the list of authentication methods
	methods := make([]byte, nMethods)
	if _, err := io.ReadFull(reader, methods); err != nil {
		return false
	}

	// We only support username/password authentication
	if !contains(methods, authMethodUserPass) {
		writer.Write([]byte{5, authMethodNoAcceptable})
		return false
	}

	// Accept username/password authentication method
	writer.Write([]byte{5, authMethodUserPass})

	// Now, proceed to handle username/password authentication
	return a.handleUserPassAuth(reader, writer)
}

func (a *AuthHandler) handleUserPassAuth(reader *bufio.Reader, writer io.Writer) bool {
	// Read the authentication version (should be 1 for username/password)
	ver, err := reader.ReadByte()
	if err != nil || ver != 1 {
		return false
	}

	// Read the length of the username
	ulen, err := reader.ReadByte()
	if err != nil {
		return false
	}

	// Read the username
	user := make([]byte, ulen)
	if _, err := io.ReadFull(reader, user); err != nil {
		return false
	}

	// Read the length of the password
	plen, err := reader.ReadByte()
	if err != nil {
		return false
	}

	// Read the password
	pass := make([]byte, plen)
	if _, err := io.ReadFull(reader, pass); err != nil {
		return false
	}

	// Validate credentials
	if !a.ValidateCredentials(string(user), string(pass)) {
		// Authentication failed, send failure response
		writer.Write([]byte{1, 1}) // Auth failure response
		return false
	}

	// Authentication successful, send success response
	writer.Write([]byte{1, 0}) // Auth success response
	return true
}

// Helper function to check if a value exists in a byte slice
func contains(slice []byte, value byte) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}
