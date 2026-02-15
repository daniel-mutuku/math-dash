package config

import (
	"time"
)

// Game Configuration
const (
	// Server configuration
	ServerHost = "localhost"
	ServerPort = ":9000"

	// Game settings
	DefaultQuestionCount = 5
	ResponseTimeout      = 30 * time.Second
	MaxPlayersPerRoom    = 2

	// Math operators for question generation
	MinNumber = 10
	MaxNumber = 100
)

var MathOperators = []string{"+", "-", "*"}
