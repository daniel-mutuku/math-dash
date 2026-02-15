package questiongenerator

import (
	"fmt"
	"math-dash/internals/config"
	"math-dash/internals/types"
	"math-dash/internals/utils"
	"strconv"
)

// GenerateRandomProblems generates a slice of random math questions
func GenerateRandomProblems(numberOfQuestions int) []types.Question {
	questions := make([]types.Question, numberOfQuestions)

	for i := 0; i < numberOfQuestions; i++ {
		questions[i] = generateSingleQuestion()
	}

	return questions
}

// generateSingleQuestion generates a single random math question
func generateSingleQuestion() types.Question {
	randomIndex := utils.RandomInt(0, len(config.MathOperators)-1)
	operator := config.MathOperators[randomIndex]

	numOne := utils.RandomInt(config.MinNumber, config.MaxNumber)
	numTwo := utils.RandomInt(config.MinNumber, config.MaxNumber)

	var answer int

	switch operator {
	case "+":
		answer = numOne + numTwo
	case "-":
		answer = numOne - numTwo
	case "*":
		answer = numOne * numTwo
	}

	body := fmt.Sprintf("%d %s %d", numOne, operator, numTwo)

	return types.Question{
		Body:   body,
		Answer: strconv.Itoa(answer),
	}
}
