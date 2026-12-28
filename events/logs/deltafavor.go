package logs

import (
	"strconv"
	"strings"
)

type DeltaFavor struct {
	Npc   string
	Delta float32
}

func (f DeltaFavor) Summary() string {
	var sb strings.Builder
	sb.WriteString(f.Npc)
	sb.WriteString(": ")

	if f.Delta > 0 {
		sb.WriteRune('+')
	}

	sb.WriteString(strconv.FormatFloat(float64(f.Delta), 'f', 2, 32))

	return sb.String()
}
