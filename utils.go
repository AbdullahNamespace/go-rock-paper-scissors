package main

import (
	"fmt"
	"math/rand/v2"
)

// ============================================================================
// utils.go
// ============================================================================
// Purpose | الغرض:
// General-purpose helper functions shared across the project:
//   - printError(prompt string)
//   - randomNumber(min, max int) int
//   - getComputerChoice() GameChoice
//
// دوال مساعدة عامة تُستخدم عبر المشروع:
//   - printError: طباعة رسالة خطأ
//   - randomNumber: توليد رقم عشوائي ضمن نطاق
//   - getComputerChoice: اختيار حركة الحاسوب عشوائيًا
// ============================================================================

func printError(prompt string) {
	fmt.Printf("X Error : %s\n", prompt)
}

func randomNumber(min, max int) int {
	return rand.IntN(max-min+1) + min
}

func getComputerChoice() gameChoice {
	return gameChoice(randomNumber(1, 3))
}

func isNumberInRange(number, min, max int) bool {
	return number >= min && number <= max
}

func countWinners(n Winner, game GameResults) int {
	counter := 0

	for _, value := range game.result {
		if n == value.winner {
			counter++
		}
	}

	return counter
}
