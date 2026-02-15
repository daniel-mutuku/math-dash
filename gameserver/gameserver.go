package gameserver

import (
	"math-dash/internals/config"
	"math-dash/internals/handlers"
	"math-dash/internals/logger"
	"math-dash/internals/types"
	"net"
)

// Server represents the game server
type Server struct {
	gameHandler *handlers.GameHandler
	roomManager *types.GameRoomManager
}

// NewServer creates a new game server
func NewServer() *Server {
	roomManager := types.NewGameRoomManager()
	gameHandler := handlers.NewGameHandler(roomManager)

	return &Server{
		gameHandler: gameHandler,
		roomManager: roomManager,
	}
}

// Start starts the game server
func (s *Server) Start() error {
	addr, err := net.ResolveTCPAddr("tcp", config.ServerPort)
	if err != nil {
		logger.Error("Failed to resolve TCP address %s: %v", config.ServerPort, err)
		return err
	}

	listener, err := net.ListenTCP("tcp", addr)
	if err != nil {
		logger.Error("Failed to create TCP listener on %s: %v", config.ServerPort, err)
		return err
	}

	defer listener.Close()

	logger.Info("Game server started on %s%s", config.ServerHost, config.ServerPort)

	for {
		conn, err := listener.Accept()
		if err != nil {
			logger.Error("Failed to accept connection: %v", err)
			continue
		}

		// Handle connection in a separate goroutine
		go s.gameHandler.HandleConnection(conn)
	}
}

// CreateServer starts the game server (backward compatibility)
func CreateServer() {
	server := NewServer()
	if err := server.Start(); err != nil {
		logger.Fatal("Server error: %v", err)
	}
}
