package main

import (
	"fmt"
	"strings"
)

// ============================================================================
// output.go
// ============================================================================
// Purpose | الغرض:
// Functions responsible for displaying results to the user:
//   - printRoundResults(round RoundInfo)
//   - printGameResults(results GameResults)
//
// دوال مسؤولة عن عرض النتائج للمستخدم:
//   - printRoundResults: طباعة نتيجة جولة واحدة
//   - printGameResults: طباعة النتيجة الإجمالية للعبة
// ============================================================================

func printRoundResults(round RoundInfo) {
	fmt.Println(strings.Repeat("_", 48))
	fmt.Printf("🏁 [ROUND %d]\n", round.roundNumber)
	fmt.Printf("  👤 Player  : %s\n", round.playerChoice)
	fmt.Printf("  💻 Computer: %s\n", round.computerChoice)
	fmt.Printf("  🏆 Winner  : %s\n", round.winner)
	fmt.Println(strings.Repeat("_", 48))
	fmt.Println()
}

func printGameResults(results GameResults) {
	fmt.Println()
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("🎮  GAME OVER - FINAL RESULTS  🎮")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println()

	if len(results.result) == 0 {
		fmt.Println("⚠️  No rounds were played!")
		fmt.Println(strings.Repeat("=", 50))
		return
	}

	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("    Game Round        : %d\n", len(results.result))
	fmt.Printf("    Player1 Won times : %d\n", countWinners(Player1, results))
	fmt.Printf("    Computer Won times: %d\n", countWinners(Computer, results))
	fmt.Printf("    Draw times        : %d\n", countWinners(Draw, results))
	fmt.Printf("🏆  FINAL WINNER      : %s🏆\n", results.winner)
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println()
}
