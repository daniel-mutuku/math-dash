package logger

import (
	"log"
	"os"
)

var (
	infoLogger  = log.New(os.Stdout, "[INFO] ", log.LstdFlags)
	errorLogger = log.New(os.Stderr, "[ERROR] ", log.LstdFlags)
	debugLogger = log.New(os.Stdout, "[DEBUG] ", log.LstdFlags)
)

// Info logs informational messages
func Info(message string, args ...interface{}) {
	infoLogger.Printf(message, args...)
}

// Error logs error messages
func Error(message string, args ...interface{}) {
	errorLogger.Printf(message, args...)
}

// Debug logs debug messages
func Debug(message string, args ...interface{}) {
	debugLogger.Printf(message, args...)
}

// Fatal logs a fatal error and exits
func Fatal(message string, args ...interface{}) {
	errorLogger.Fatalf(message, args...)
}
