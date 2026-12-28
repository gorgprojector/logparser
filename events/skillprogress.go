package events

type SkillProgress struct {
	Level                int
	BonusLevels          int
	XpTowardNextLevel    int
	XpNeededForNextLevel int
	Abilities            []string
}
