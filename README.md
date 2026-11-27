# net-cat (TCPChat)

A multi-client TCP group chat server implemented in Go, recreating the core behavior of the Unix `nc` (NetCat) utility using a concurrent Server-Client architecture.

## Features
- **TCP Server-Client Architecture:** Listens on port `8989` by default or a custom port specified via CLI arguments.
- **Concurrency & Thread Safety:** Uses Go-routines to handle each connected client independently and `sync.Mutex` to safely synchronize shared client lists and message history.
- **Connection Limit:** Supports up to **10 simultaneous connections** and cleanly rejects excess connections.
- **Onboarding & History Sync:** Greets new clients with the Linux Tux ASCII banner, enforces a non-empty username, replays all prior chat history upon joining, and broadcasts join/leave notifications.
- **Message Formatting & Filtering:** Timestamps all messages as `[YYYY-MM-DD HH:MM:SS][Username]:Message` and ignores empty/whitespace-only messages.
- **Graceful Disconnects:** Handles client exits (`Ctrl+C` / EOF) cleanly without disrupting other connected users.

## Project Structure
```text
net-cat/
├── main.go                     # Entry point: CLI argument parsing & server startup
├── go.mod                      # Go module definition
├── README.md                   # Project documentation
├── internal/
│   ├── server/
│   │   ├── server.go           # TCP listener, accept loop & max-10 connection guard
│   │   ├── client.go           # Per-client goroutine lifecycle & input handling
│   │   ├── hub.go              # Thread-safe client registry, history & broadcaster
│   │   └── logo.go             # Welcome banner & Linux Tux ASCII art
│   └── utils/
│       └── format.go           # Timestamp formatting & message sanitization
└── tests/
    └── server_test.go          # Automated unit & integration tests

## worked on this project:
 - Lujayn 
 - Shaikha
 - Fatima 

    ## how to run
    1- go run .
    2- go to another terminal to act as the client 
    3-  paste this "nc localhost 8989"
    4- copy 2-3 if u need more clients in the gc
