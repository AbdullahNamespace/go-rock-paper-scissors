package main

// ============================================================================
// main.go
// ============================================================================
// Purpose | الغرض:
// Program entry point. Controls the replay loop:
//   - startGame()
//   - main()
//
// نقطة دخول البرنامج. يتحكم في حلقة إعادة اللعب:
//   - startGame: حلقة تشغيل اللعبة وسؤال المستخدم عن الإعادة
//   - main: نقطة البداية
//
// ============================================================================

func startGame() {
	for {
		numberOfRounds := readRoundsCount()

		game := playGame(numberOfRounds)
		printGameResults(game)

		if readPlayAgain() {
			continue
		}

		break
	}
}

func main() {
	startGame()
}
