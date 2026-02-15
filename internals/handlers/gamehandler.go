package handlers

import (
	"bufio"
	"fmt"
	"math-dash/internals/config"
	"math-dash/internals/logger"
	"math-dash/internals/questiongenerator"
	"math-dash/internals/types"
	"math-dash/internals/utils"
	"net"
	"strings"
)

// GameHandler handles game connection logic
type GameHandler struct {
	roomManager *types.GameRoomManager
}

// NewGameHandler creates a new game handler
func NewGameHandler(roomManager *types.GameRoomManager) *GameHandler {
	return &GameHandler{
		roomManager: roomManager,
	}
}

// HandleConnection handles a new player connection
func (gh *GameHandler) HandleConnection(conn net.Conn) {
	defer conn.Close()

	logger.Info("New connection from %s", conn.RemoteAddr())

	// Send welcome message
	_, _ = fmt.Fprintf(conn, "Welcome to Math Dash Game!\n")
	_, _ = fmt.Fprintf(conn, "Commands:\n")
	_, _ = fmt.Fprintf(conn, "  CREATE - Create a new game room\n")
	_, _ = fmt.Fprintf(conn, "  JOIN <roomID> - Join an existing room\n")

	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			logger.Debug("Connection closed from %s", conn.RemoteAddr())
			gh.cleanupPlayerConnections(conn)
			return
		}

		message = strings.TrimSpace(message)
		if message == "" {
			continue
		}

		// Check if player is in an active game
		if gh.handleActiveGameAnswer(conn, message) {
			continue
		}

		// Handle CREATE/JOIN commands
		gh.handleCommand(conn, message)
	}
}

// handleActiveGameAnswer handles answers during an active game
func (gh *GameHandler) handleActiveGameAnswer(conn net.Conn, message string) bool {
	rooms := gh.roomManager.AllRooms()

	for _, room := range rooms {
		if room.GameStarted && (room.PlayerOne == conn || room.PlayerTwo == conn) {
			room.AnswerChannel <- types.PlayerAnswer{
				Conn:    conn,
				Message: message,
			}
			return true
		}
	}

	return false
}

// handleCommand handles CREATE and JOIN commands
func (gh *GameHandler) handleCommand(conn net.Conn, command string) {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return
	}

	cmd := strings.ToUpper(parts[0])

	switch cmd {
	case "CREATE":
		gh.handleCreate(conn)
	case "JOIN":
		if len(parts) < 2 {
			_, _ = fmt.Fprintf(conn, "Usage: JOIN <roomID>\n")
			return
		}
		gh.handleJoin(conn, parts[1])
	default:
		_, _ = fmt.Fprintf(conn, "Unknown command. Use CREATE or JOIN <roomID>\n")
	}
}

// handleCreate creates a new game room
func (gh *GameHandler) handleCreate(conn net.Conn) {
	roomID := utils.RandomString(6)
	questions := questiongenerator.GenerateRandomProblems(config.DefaultQuestionCount)

	gh.roomManager.CreateRoom(roomID, conn, questions)

	logger.Info("Room created: %s by %s", roomID, conn.RemoteAddr())
	_, _ = fmt.Fprintf(conn, "Room created with ID: %s\n", roomID)
	_, _ = fmt.Fprintf(conn, "Waiting for another player to join...\n")
}

// handleJoin joins an existing game room
func (gh *GameHandler) handleJoin(conn net.Conn, roomID string) {
	room, exists := gh.roomManager.GetRoom(roomID)
	if !exists {
		logger.Debug("Join attempt failed: room not found - %s", roomID)
		_, _ = fmt.Fprintf(conn, "Error: Room not found\n")
		return
	}

	// Prevent same player from joining own room
	if room.PlayerOne == conn {
		_, _ = fmt.Fprintf(conn, "Error: You cannot join your own room\n")
		return
	}

	// Prevent room overflow
	if room.PlayerTwo != nil {
		logger.Debug("Join attempt failed: room full - %s", roomID)
		_, _ = fmt.Fprintf(conn, "Error: Room is full\n")
		return
	}

	// Add player and start game
	room.Mu.Lock()
	room.PlayerTwo = conn
	room.GameStarted = true
	room.AnswerChannel = make(chan types.PlayerAnswer, 1)
	room.Mu.Unlock()

	logger.Info("Player joined room: %s from %s", roomID, conn.RemoteAddr())
	_, _ = fmt.Fprintf(room.PlayerOne, "Player 2 has joined! Game starting...\n")
	_, _ = fmt.Fprintf(room.PlayerTwo, "Joined room %s. Game starting...\n", roomID)

	// Start the game
	go gh.startGame(room)
}

// startGame runs the game logic for a room
func (gh *GameHandler) startGame(room *types.GameRoom) {
	defer gh.endGame(room)

	for room.CurrentQuestion < len(room.Questions) {
		question := room.Questions[room.CurrentQuestion]

		_, _ = fmt.Fprintf(room.PlayerOne, "Q%d: %s\n", room.CurrentQuestion+1, question.Body)
		_, _ = fmt.Fprintf(room.PlayerTwo, "Q%d: %s\n", room.CurrentQuestion+1, question.Body)

		gh.processAnswers(room, question)
		room.CurrentQuestion++
	}
}

// processAnswers processes player answers for a question
func (gh *GameHandler) processAnswers(room *types.GameRoom, question types.Question) {
	for {
		answer := <-room.AnswerChannel

		if answer.Message == question.Answer {
			if answer.Conn == room.PlayerOne {
				room.PlayerOneScore++
				_, _ = fmt.Fprintf(room.PlayerOne, "✓ Correct!\n")
				_, _ = fmt.Fprintf(room.PlayerTwo, "✗ Opponent answered correctly\n")
			} else {
				room.PlayerTwoScore++
				_, _ = fmt.Fprintf(room.PlayerTwo, "✓ Correct!\n")
				_, _ = fmt.Fprintf(room.PlayerOne, "✗ Opponent answered correctly\n")
			}
			break
		} else {
			_, _ = fmt.Fprintf(answer.Conn, "✗ Wrong answer, try again\n")
		}
	}
}

// endGame ends the game and declares a winner
func (gh *GameHandler) endGame(room *types.GameRoom) {
	logger.Info("Game ended: %s (P1: %d, P2: %d)", room.GameID, room.PlayerOneScore, room.PlayerTwoScore)

	// Declare winner
	if room.PlayerOneScore > room.PlayerTwoScore {
		_, _ = fmt.Fprintf(room.PlayerOne, "\nYou WIN! Final Score: %d-%d\n", room.PlayerOneScore, room.PlayerTwoScore)
		_, _ = fmt.Fprintf(room.PlayerTwo, "\nYou LOST! Final Score: %d-%d\n", room.PlayerTwoScore, room.PlayerOneScore)
	} else if room.PlayerTwoScore > room.PlayerOneScore {
		_, _ = fmt.Fprintf(room.PlayerTwo, "\nYou WIN! Final Score: %d-%d\n", room.PlayerTwoScore, room.PlayerOneScore)
		_, _ = fmt.Fprintf(room.PlayerOne, "\nYou LOST! Final Score: %d-%d\n", room.PlayerOneScore, room.PlayerTwoScore)
	} else {
		_, _ = fmt.Fprintf(room.PlayerOne, "\nIt's a DRAW! Final Score: %d-%d\n", room.PlayerOneScore, room.PlayerTwoScore)
		_, _ = fmt.Fprintf(room.PlayerTwo, "\nIt's a DRAW! Final Score: %d-%d\n", room.PlayerTwoScore, room.PlayerOneScore)
	}

	// Close connections
	_ = room.PlayerOne.Close()
	if room.PlayerTwo != nil {
		_ = room.PlayerTwo.Close()
	}

	// Remove room
	gh.roomManager.DeleteRoom(room.GameID)
}

// cleanupPlayerConnections removes a player from any active games
func (gh *GameHandler) cleanupPlayerConnections(conn net.Conn) {
	rooms := gh.roomManager.AllRooms()

	for roomID, room := range rooms {
		if room.PlayerOne == conn || room.PlayerTwo == conn {
			if !room.GameStarted {
				gh.roomManager.DeleteRoom(roomID)
				logger.Info("Removed empty room: %s", roomID)
			}
		}
	}
}
