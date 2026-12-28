package events

type NpcProgress struct {
	FavorLevel    FavorLevel
	Favor         float32
	CouncilsSpent int
	PlayerNotes   string
}
