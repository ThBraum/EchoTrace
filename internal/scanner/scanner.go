package scanner

import (
	"fmt"
	"net"
	"time"
)

// Tries to connect to the port. Returns true if open.
// Tenta conectar na porta. Retorna true se aberta.
func ScanPort(protocol, hostname string, port int) bool {
	address := fmt.Sprintf("%s:%d", hostname, port)

	// Tries to connect with a 1-second timeout.
	// Tenta conectar com limite de 1 segundo.
	conn, err := net.DialTimeout(protocol, address, 1*time.Second)

	if err != nil {
		return false
	}

	// Closes connection to free resources.
	// Fecha conexão para liberar recursos.
	conn.Close()
	return true
}
