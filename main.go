package main

import (
	"fmt"
	"math-dash/gameserver"
	"math-dash/player"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "gameserver":
		gameserver.CreateServer()
	case "player":
		player.JoinGame()
	case "help":
		printUsage()
	default:
		fmt.Printf("Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

// printUsage prints the usage information
func printUsage() {
	fmt.Println("Math Dash Game - Usage:")
	fmt.Println("  go run main.go gameserver    - Start the game server")
	fmt.Println("  go run main.go player        - Start a game client")
	fmt.Println("  go run main.go help          - Show this help message")
}
