package logs

import (
	"strconv"
	"strings"
)

type AddItem struct {
	Name         string
	TypeId       int
	Stack        int
	FromName     string
	FromEntityId int
}

func (i AddItem) Summary() string {
	sb := strings.Builder{}
	sb.WriteString("Received ")
	if i.Stack > 1 {
		sb.WriteString(strconv.Itoa(i.Stack))
		sb.WriteString("x ")
	}
	sb.WriteString(i.Name)

	if i.FromName != "" {
		sb.WriteString(" From ")
		sb.WriteString(i.FromName)
	}
	return sb.String()
}
