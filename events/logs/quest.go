package logs

import "strconv"

type Quest struct {
	QuestId int
}

func (q Quest) Summary() string {
	return strconv.Itoa(q.QuestId)
}
