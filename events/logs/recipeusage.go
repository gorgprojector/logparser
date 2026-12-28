package logs

import (
	"strconv"
	"strings"
)

type RecipeUsage struct {
	RecipeName  string
	RecipeId    int
	Completions int
}

func (u RecipeUsage) Summary() string {
	var sb strings.Builder

	sb.WriteString(u.RecipeName)
	sb.WriteString(" (")
	sb.WriteString(strconv.Itoa(u.Completions))
	sb.WriteRune(')')

	return sb.String()
}
