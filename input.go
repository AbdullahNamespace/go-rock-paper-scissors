package main

import (
	"fmt"
	"strconv"
	"strings"
)

// ============================================================================
// input.go
// ============================================================================
// Purpose | الغرض:
// User input handling functions:
//   - readString(prompt string) string
//   - readNumber(prompt string) int
//   - readPlayerChoice() GameChoice
//   - readPlayAgain() bool
//
// دوال قراءة مدخلات المستخدم:
//   - readString: قراءة نص من المستخدم
//   - readNumber: قراءة رقم صحيح مع التحقق من الصحة
//   - readPlayerChoice: قراءة اختيار اللاعب (1-3) مع التحقق
//   - readPlayAgain: سؤال المستخدم عن إعادة اللعب
// ============================================================================

func readString(prompt string) string {
	fmt.Printf("%s : ", prompt)

	var input string

	fmt.Scan(&input)

	return input
}

func readNumber(prompt string) int {
	for {
		input := readString(prompt)

		inputNumber, err := strconv.Atoi(input)

		if err != nil {
			printError("Invalid input please enter a valid number!")
			continue
		}
		return inputNumber
	}
}

func readPlayerChoice() gameChoice {
	for {
		input := readNumber("Please enter your choice [1]:Rock, [2]:Paper, [3]:Scissors ")
		if isNumberInRange(input, 1, 3) {
			return gameChoice(input)
		}
		printError("Invalid input! Please enter a number between 1 and 3")
	}
}

func readPlayAgain() bool {
	for {
		input := readString("Do you want to play again? (yes/no): ")
		input = strings.ToLower(input)

		switch input {
		case "y", "yes", "t", "true", "1":
			return true
		case "n", "no", "f", "false", "0":
			return false
		}

		printError("Invalid input! Please enter 'yes' or 'no'")
	}
}

func readRoundsCount() int {
	return readNumber("Enter number of rounds")
}
