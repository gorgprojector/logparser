package logs

import (
	"strconv"
	"strings"
)

type EarnedXP struct {
	Skill    string
	XP       int
	OldLevel int
	NewLevel int
}

func (x EarnedXP) Summary() string {
	var sb strings.Builder
	sb.WriteString(x.Skill)
	sb.WriteString(": +")
	sb.WriteString(strconv.Itoa(x.XP))
	sb.WriteString(" XP.")

	if x.OldLevel != x.NewLevel {
		sb.WriteString(" Level Up!")
	}

	return sb.String()
}
