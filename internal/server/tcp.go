// Package server provides the TCP server implementation for serving environment variables.
package server

import (
	"fmt"
	"log"
	"net"

	"envar/internal/protocol"
)

// Start begins listening on the specified port and serves the environment variables.
func Start(port int, vars map[string]string) error {
	addr := fmt.Sprintf(":%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}
	log.Printf("envar server listening on %s (loaded %d vars)", addr, len(vars))

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}
		go handleConnection(conn, vars)
	}
}

func handleConnection(conn net.Conn, vars map[string]string) {
	defer func() {
		if err := conn.Close(); err != nil {
			log.Printf("Warning: failed to close connection from %s: %v", conn.RemoteAddr().String(), err)
		}
	}()

	if err := protocol.WritePayload(conn, vars); err != nil {
		log.Printf("Error writing payload to %s: %v", conn.RemoteAddr().String(), err)
		return
	}

	log.Printf("Successfully sent %d variables to %s", len(vars), conn.RemoteAddr().String())
}
