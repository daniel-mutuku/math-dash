package utils

import (
	"math/rand"
)

// RandomString generates a random string of given length
func RandomString(length int) string {
	letters := "abcdefghijklmnopqrstuvwxyz"
	result := make([]byte, length)
	for i := range result {
		result[i] = letters[rand.Intn(len(letters))]
	}
	return string(result)
}

// RandomInt generates a random integer between min and max (inclusive)
func RandomInt(min, max int) int {
	if min > max {
		min, max = max, min
	}
	return rand.Intn(max-min+1) + min
}
