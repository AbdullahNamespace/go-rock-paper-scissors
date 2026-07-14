package main

// ============================================================================
// game.go
// ============================================================================
// Purpose | الغرض:
// Core game logic and rules:
//   - whoWonTheRound(round RoundInfo) Winner
//   - whoWonTheGame(player1Wins, computerWins int) Winner
//   - playGame(totalRounds int) GameResults
//
// منطق اللعبة الأساسي وقواعدها:
//   - whoWonTheRound: تحديد الفائز بجولة واحدة
//   - whoWonTheGame: تحديد الفائز النهائي بناءً على مجموع الجولات
//   - playGame: تشغيل اللعبة لعدد جولات محدد وإرجاع النتائج
// ============================================================================

func whoWonTheRound(round RoundInfo) Winner {
	if round.computerChoice == round.playerChoice {
		return Draw
	}

	switch round.playerChoice {
	case Paper:
		if round.computerChoice == Rock {
			return Player1
		}

	case Rock:
		if round.computerChoice == Scissors {
			return Player1
		}
	case Scissors:
		if round.computerChoice == Paper {
			return Player1
		}
	}

	return Computer
}

func whoWonTheGame(player1Wins, computerWins int) Winner {
	if player1Wins == computerWins {
		return Draw
	}
	if player1Wins > computerWins {
		return Player1
	}
	return Computer
}

func playGame(totalRounds int) GameResults {
	var game GameResults
	player1Wins := 0
	computerWins := 0

	for roundNumber := range totalRounds {
		var round RoundInfo
		round.roundNumber = roundNumber + 1
		round.playerChoice = readPlayerChoice()
		round.computerChoice = getComputerChoice()
		winner := whoWonTheRound(round)
		round.winner = winner

		switch winner {
		case Player1:
			player1Wins++
		case Computer:
			computerWins++
		}

		printRoundResults(round)
		game.result = append(game.result, round)
	}

	game.winner = whoWonTheGame(player1Wins, computerWins)
	return game
}
