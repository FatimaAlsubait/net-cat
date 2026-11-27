package server

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

	"net-cat/internal/utils"
)

// HandleClient runs in its own Go-routine for each user who connects via nc
func (h *Hub) HandleClient(conn net.Conn) {
	defer conn.Close() //if a client goes out it makes sure it closes so zero conn or no leaking

	// 1. Send welcome message +  Logo constant + name prompt
	fmt.Fprint(conn, "Welcome to TCP-Chat!\n")
	fmt.Fprint(conn, Logo)
	fmt.Fprint(conn, "\n[ENTER YOUR NAME]: ")

	reader := bufio.NewReader(conn) //non empty name
	var name string

	// 2. Ask for a non-empty name until a valid one is entered
	for {
		rawName, err := reader.ReadString('\n')
		if err != nil {
			return // Client disconnected before entering a name
		}
		name = strings.TrimSpace(rawName) //making sure there is no spaces by accident
		if name != "" {
			break
		}
		fmt.Fprint(conn, "[ENTER YOUR NAME]: ")
	}

	// 3. Register client & schedule cleanup on disconnect
	client := &Client{ //struct
		Conn: conn,
		Name: name,
	}
	h.AddClient(client)          //name entered the chat
	defer h.RemoveClient(client) //name out the chat

	// 4. Show initial live typing prompt
	fmt.Fprintf(conn, "[%s][%s]:", time.Now().Format("2006-01-02 15:04:05"), client.Name) //usinf it for real time format

	// 5. Listen for incoming messages from this user
	for {
		rawMsg, err := reader.ReadString('\n')
		if err != nil {
			break // Client pressed Ctrl+C or closed terminal
		}

		cleanMsg := strings.TrimSpace(rawMsg)
		now := time.Now().Format("2006-01-02 15:04:05")
		prompt := fmt.Sprintf("[%s][%s]:", now, client.Name)

		// Do not broadcast empty messages
		if cleanMsg == "" {
			fmt.Fprint(conn, prompt)
			continue
		}
		//this is where we changed the time so it even brodact to the sender even after waiting for a while
		// Format using utils.FormatMessage & broadcast to ALL clients (including sender!)
		formatted := utils.FormatMessage(client.Name, cleanMsg)
		h.Broadcast(conn, formatted, true)

		fmt.Fprint(conn, prompt)
	}
}
