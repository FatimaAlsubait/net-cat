# Net-Cat (TCPChat)

Welcome to Net-Cat! In this project, we recreate the basic functionality of the NetCat command-line utility by developing a multi-client group chat using Go and TCP networking.

The application allows multiple users to connect to a central server, communicate with one another in real time, and receive updates whenever someone joins or leaves the chat.

## Objectives

The main objective of this project is to understand how network communication works through a Server-Client architecture.

By building this application, we explore how a TCP server can listen for incoming connections, manage multiple clients simultaneously, and allow them to exchange messages through a shared chat environment.

## Introduction

NetCat (`nc`) is a command-line networking utility used to read and write data across network connections. It supports communication using protocols such as TCP and UDP.

In this project, we recreate part of its functionality by developing a TCP-based group chat system where one server manages multiple connected clients.

The application must support the following features:

- **TCP Communication:** Establishes a connection between one server and multiple clients.
- **Username Requirement:** Every client must enter a non-empty username before joining the chat.
- **Connection Management:** Supports a maximum of 10 simultaneous client connections and rejects additional connections.
- **Message Broadcasting:** Allows clients to send messages that are delivered to all connected users.
- **Message Formatting:** Displays messages with a timestamp and the sender's username using the format `[YYYY-MM-DD HH:MM:SS][Username]:Message`.
- **Empty Message Filtering:** Ignores messages containing only whitespace.
- **Chat History:** Sends previously recorded chat messages to newly connected clients.
- **Join Notifications:** Notifies existing clients whenever a new user joins the chat.
- **Leave Notifications:** Informs remaining clients when someone disconnects.
- **Graceful Disconnection:** Allows clients to leave without interrupting the other active connections.

## Technical Requirements

The project is developed using **Go (Golang)** and incorporates the following concepts:

- TCP server and client communication.
- Go routines for handling multiple clients concurrently.
- Mutexes (`sync.Mutex`) for protecting shared resources.
- Network connections and socket handling.
- Error handling for server-side and client-side operations.
- Structured code and good programming practices.

## Project Structure

```text
net-cat/
│
├── main.go
├── go.mod
├── README.md
│
├── internal/
│   ├── server/
│   │   ├── server.go
│   │   ├── client.go
│   │   ├── hub.go
│   │   └── logo.go
│   │
│   └── utils/
│       └── format.go
│
└── tests/
    └── server_test.go
```

### File Description

- **main.go:** Handles command-line arguments and starts the chat server.
- **server.go:** Creates the TCP listener, accepts incoming connections and manages the connection limit.
- **client.go:** Handles individual client connections and incoming messages.
- **hub.go:** Manages connected clients, chat history and message broadcasting.
- **logo.go:** Contains the welcome message and Linux Tux ASCII banner.
- **format.go:** Handles message formatting, timestamps and whitespace filtering.
- **server_test.go:** Contains automated tests for server and chat functionality.

## Usage

### 1. Start the Server

Run the following command from the project directory:

```bash
go run .
```

The server will start listening on the default port:

```text
Listening on the port :8989
```

You can also specify a custom port:

```bash
go run . 2525
```

The server will then listen on port `2525`.

### 2. Connect a Client

Open another terminal window and connect using:

```bash
nc localhost 8989
```

If you are using a custom port, replace `8989` with your chosen port.

### 3. Enter Your Username

After connecting, the server displays a welcome message with the Linux Tux ASCII banner and prompts the client to enter a username.

```text
Welcome to TCP-Chat!

[ENTER YOUR NAME]:
```

Enter a non-empty username to join the chat.

### 4. Connect Multiple Clients

To simulate a group chat, open additional terminal windows and run the same connection command.

Each terminal represents a separate client, allowing you to exchange messages between users.

### 5. Exit the Chat

Clients can disconnect from the chat using `Ctrl+C` or by closing their connection. Other connected users will receive a notification that the client has left.

## How It Works

1. The server starts and listens for incoming TCP connections.
2. When a client connects, the server checks the connection limit.
3. The client receives the welcome banner and is asked to enter a username.
4. Once a valid username is provided, the client joins the chat.
5. Previous chat messages are sent to the newly connected client.
6. Messages sent by any client are formatted and broadcast to all connected users.
7. When a client disconnects, the server removes them and broadcasts a departure notification.

## Allowed Packages

The project uses the permitted Go standard library packages, including:

- `io`
- `log`
- `os`
- `fmt`
- `net`
- `sync`
- `time`
- `bufio`
- `errors`
- `strings`
- `reflect`

## What We Learned

Throughout this project, we gained practical experience with:

- TCP and UDP networking concepts.
- TCP connections and sockets.
- Server-Client architecture.
- Go concurrency and parallel execution.
- Goroutines and Mutexes.
- Managing shared data safely.
- Handling multiple network connections.
- Working with IP addresses and ports.
- Error handling and automated testing.

## Team Members

This project was developed collaboratively by:

- Lujayn
- Fatima
- Shaikha
