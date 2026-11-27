package main

import (
	"fmt"
	"os"

	"net-cat/internal/server"
)

func main() {
	const defaultPort = 8989

	port := defaultPort

	// Check how many arguments were provided.
	if len(os.Args) > 2 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}

	// If a custom port was provided, validate it.
	if len(os.Args) == 2 {
		portText := os.Args[1]

		// Make sure the port contains only digits.
		for _, char := range portText {
			if char < '0' || char > '9' {
				fmt.Println("[USAGE]: ./TCPChat $port")
				return
			}
		}

		var customPort int

		_, err := fmt.Sscanf(portText, "%d", &customPort)
		if err != nil || customPort < 1 || customPort > 65535 {
			fmt.Println("[USAGE]: ./TCPChat $port")
			return
		}

		port = customPort
	}

	// Start the TCP server.
	err := server.Start(fmt.Sprintf("%d", port))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Server error:", err)
		os.Exit(1)
	}
}
