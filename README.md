# Math Dash Game

A multiplayer network-based math quiz game built in Go. Players connect to a central game server, create or join game rooms, and compete in real-time by solving math problems.

## Features

- **Real-time Multiplayer**: Two players can compete simultaneously in a game room
- **Random Question Generation**: Math questions with +, -, and * operators
- **Scoring System**: Players earn points for correct answers
- **Room Management**: Create private rooms with unique IDs or join existing ones
- **Thread-Safe Operations**: Proper synchronization using mutexes
- **Error Handling**: Comprehensive error handling with structured logging

## Usage

### Starting the Server

```bash
go run main.go gameserver
```

The server will start on `localhost:9000` and wait for player connections.

### Starting a Client

In a separate terminal:

```bash
go run main.go player
```

This connects to the game server running on `localhost:9000`.

### Game Commands

- **CREATE**: Create a new game room and wait for another player
- **JOIN <roomID>**: Join an existing room by room ID

### Example Game Flow

1. Terminal 1: `go run main.go gameserver` → Server starts
2. Terminal 2: `go run main.go player` → Player 1 connects
   - Enters: `CREATE` → Room ID: `abc123`
3. Terminal 3: `go run main.go player` → Player 2 connects
   - Enters: `JOIN abc123` → Game starts
4. Players solve 10 math questions
5. Winner is announced

## Key Components

### GameServer

- Manages TCP server lifecycle
- Creates game handler instances
- Accepts and manages client connections

### GameHandler

- Processes CREATE and JOIN commands
- Manages game room lifecycle
- Handles question answering and scoring
- Implements game loop logic

### GameRoomManager

- Thread-safe room creation and deletion
- Room lookup and retrieval
- Uses RWMutex for concurrent access

### Question Generator

- Generates random math problems
- Supports +, -, and * operators
- Configurable number range (10-100 by default)

### Game Client

- Establishes connection to server
- Handles concurrent I/O (read from server, write from stdin)
- Manages user interaction

## Configuration

All game configuration is centralized in `internals/config/config.go`:

```go
const (
    ServerHost           = "localhost"
    ServerPort           = ":9000"
    DefaultQuestionCount = 10
    MinNumber            = 10
    MaxNumber            = 100
)
```

Modify these constants to adjust game behavior.

## Running Multiple Games

The server supports unlimited concurrent games. Each game:

- Has a unique room ID
- Supports exactly 2 players
- Is independent of other games
- Has separate question sets and scores

## License

MIT License
