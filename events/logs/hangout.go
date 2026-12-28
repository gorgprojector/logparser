package logs

import (
	"strings"
	"time"
)

type Hangout struct {
	Npc              string
	Description      string
	SecondsRemaining int
}

func (h Hangout) Summary() string {
	var sb strings.Builder

	sb.WriteString(h.Npc)
	sb.WriteString(": ")
	sb.WriteString(h.Description)

	dur := time.Second * time.Duration(h.SecondsRemaining)
	sb.WriteRune(' ')
	sb.WriteRune('[')
	sb.WriteString(dur.String())
	sb.WriteRune(']')

	return sb.String()
}
