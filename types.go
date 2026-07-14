package main

// ============================================================================
// types.go
// ============================================================================
// Purpose | الغرض:
// Defines the core enums and structs used across the game:
//   - GameChoice enum (rock, Paper, Scissors)
//   - Winner enum (Player1, Computer, Draw)
//   - RoundInfo struct (details of a single round)
//   - GameResults struct (aggregated results after all rounds)
//
// يحتوي على تعريفات الأنواع الأساسية المستخدمة عبر اللعبة:
//   - GameChoice: خيار اللعبة (حجر، ورقة، مقص)
//   - Winner: الفائز (اللاعب، الحاسوب، تعادل)
//   - RoundInfo: تفاصيل جولة واحدة
//   - GameResults: النتائج الإجمالية بعد كل الجولات
// ============================================================================

type gameChoice int

const (
	Rock gameChoice = iota + 1
	Paper
	Scissors
)

func (g gameChoice) String() string {
	switch g {
	case Rock:
		return "Rock"
	case Paper:
		return "Paper"
	case Scissors:
		return "Scissors"
	default:
		return ""
	}
}

type Winner int

const (
	Player1 Winner = iota + 1
	Computer
	Draw
)

func (w Winner) String() string {
	switch w {
	case Player1:
		return "Player"
	case Computer:
		return "Computer"
	case Draw:
		return "Draw"
	default:
		return ""
	}
}

type RoundInfo struct {
	roundNumber    int
	playerChoice   gameChoice
	computerChoice gameChoice
	winner         Winner
}

type GameResults struct {
	result []RoundInfo
	winner Winner
}
