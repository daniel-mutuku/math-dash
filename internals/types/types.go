package types

import (
	"net"
	"sync"
)

// Question represents a single math question
type Question struct {
	Body   string
	Answer string
}

// PlayerAnswer represents a player's answer submission
type PlayerAnswer struct {
	Conn    net.Conn
	Message string
}

// GameRoom represents a room where two players compete
type GameRoom struct {
	// Room identification
	GameID string

	// Players
	PlayerOne net.Conn
	PlayerTwo net.Conn

	// Game state
	Questions       []Question
	CurrentQuestion int
	GameStarted     bool

	// Scores
	PlayerOneScore int
	PlayerTwoScore int

	// Communication
	AnswerChannel chan PlayerAnswer

	// Synchronization
	Mu sync.RWMutex
} 

// GameRoomManager manages all active game rooms
type GameRoomManager struct {
	rooms map[string]*GameRoom
	mu    sync.RWMutex
}

// NewGameRoomManager creates a new room manager
func NewGameRoomManager() *GameRoomManager {
	return &GameRoomManager{
		rooms: make(map[string]*GameRoom),
	}
}

// CreateRoom creates a new game room
func (grm *GameRoomManager) CreateRoom(gameID string, playerOne net.Conn, questions []Question) *GameRoom {
	grm.mu.Lock()
	defer grm.mu.Unlock()

	room := &GameRoom{
		GameID:    gameID,
		PlayerOne: playerOne,
		Questions: questions,
	}
	grm.rooms[gameID] = room
	return room
}

// GetRoom retrieves a room by ID
func (grm *GameRoomManager) GetRoom(gameID string) (*GameRoom, bool) {
	grm.mu.RLock()
	defer grm.mu.RUnlock()
	room, exists := grm.rooms[gameID]
	return room, exists
}

// DeleteRoom removes a room by ID
func (grm *GameRoomManager) DeleteRoom(gameID string) {
	grm.mu.Lock()
	defer grm.mu.Unlock()
	delete(grm.rooms, gameID)
}

// AllRooms returns all active rooms
func (grm *GameRoomManager) AllRooms() map[string]*GameRoom {
	grm.mu.RLock()
	defer grm.mu.RUnlock()
	return grm.rooms
}
