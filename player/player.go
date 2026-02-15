package player

import (
	"bufio"
	"fmt"
	"math-dash/internals/config"
	"math-dash/internals/logger"
	"net"
	"os"
	"strings"
)

// GameClient represents a game client connection
type GameClient struct {
	conn net.Conn
}

// NewGameClient creates and connects a new game client
func NewGameClient() (*GameClient, error) {
	addr, err := net.ResolveTCPAddr("tcp", config.ServerPort)
	if err != nil {
		logger.Error("Failed to resolve server address: %v", err)
		return nil, err
	}

	conn, err := net.DialTCP("tcp", nil, addr)
	if err != nil {
		logger.Error("Failed to connect to server: %v", err)
		return nil, err
	}

	logger.Info("Connected to game server at %s%s", config.ServerHost, config.ServerPort)

	return &GameClient{
		conn: conn,
	}, nil
}

// closes the client connection
func (gc *GameClient) Close() error {
	if gc.conn != nil {
		return gc.conn.Close()
	}
	return nil
}

// Start starts the game client with interactive input/output
func (gc *GameClient) Start() error {
	defer gc.Close()

	// Start goroutine to read server messages
	go gc.readServerMessages()

	// Read user input and send to server
	gc.readUserInput()

	return nil
}

// readServerMessages reads messages from the server and prints them
func (gc *GameClient) readServerMessages() {
	reader := bufio.NewReader(gc.conn)

	for {
		response, err := reader.ReadString('\n')
		if err != nil {
			if err.Error() == "EOF" {
				logger.Debug("Server closed connection")
			} else {
				logger.Error("Failed to read from server: %v", err)
			}
			os.Exit(0)
		}

		response = strings.TrimSpace(response)
		if response != "" {
			fmt.Println(response)
		}
	}
}

// readUserInput reads user input from stdin and sends to server
func (gc *GameClient) readUserInput() {
	inputReader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")

		userInput, err := inputReader.ReadString('\n')
		if err != nil {
			if err.Error() == "EOF" {
				// End of input stream - exit gracefully
				break
			}
			logger.Error("Failed to read user input: %v", err)
			continue
		}

		userInput = strings.TrimSpace(userInput)
		if userInput == "" {
			continue
		}

		// Send input to server
		_, err = gc.conn.Write([]byte(userInput + "\n"))
		if err != nil {
			logger.Error("Failed to send message to server: %v", err)
			break
		}
	}
}

// JoinGame starts the game client (backward compatibility)
func JoinGame() {
	client, err := NewGameClient()
	if err != nil {
		logger.Fatal("Failed to create game client: %v", err)
	}

	if err := client.Start(); err != nil {
		logger.Fatal("Client error: %v", err)
	}
}
