
package server

import (
	"fmt"
	"log"
	"net"
)

const maxConnections = 10

// Start starts the TCP server on the specified port.
func Start(port string) error {

	// Start listening for TCP connections.
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}
	defer listener.Close()

	fmt.Println("Listening on the port :" + port)

	// Create the shared chat hub.
	hub := NewHub()

	// Limit the server to 10 simultaneous connections.
	connections := make(chan struct{}, maxConnections)

	// Continuously accept incoming clients.
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}

		// Check whether a connection slot is available.
		select {
		case connections <- struct{}{}:
			// A connection slot was successfully acquired.

		default:
			// Reject the client if the server is full.
			fmt.Fprintln(conn, "Chat is full. Try again later.")
			conn.Close()
			continue
		}

		// Handle each client in a separate goroutine.
		go func(conn net.Conn) {
			defer func() {
				<-connections
			}()

			// Let the Hub handle the client.
			hub.HandleClient(conn)

		}(conn)
	}
}
