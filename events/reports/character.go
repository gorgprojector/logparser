package reports

import (
	"fmt"
	"time"

	"github.com/gorgprojector/logparser/events"
)

type CharacterReportEvent struct {
	Character               string
	ServerName              string
	MostRecentArea          string
	TimestampValue          time.Time `json:"Timestamp"`
	Report                  string
	ReportVersion           int
	Race                    string
	HangoutNpc              string
	HangoutDescription      string
	HangoutSecondsRemaining int
	Skills                  map[string]events.SkillProgress
	RecipeCompletions       map[string]int
	CurrentStats            map[string]float32
	Currencies              map[string]int
	ActiveQuests            []string
	CompletedQuests         []string
	ActiveWorkOrders        []string
	CompletedWorkOrders     []string
	NPCs                    map[string]events.NpcProgress
	TitleIds                []int
}

func (c CharacterReportEvent) EventType() events.EventType {
	return events.EventCharacterReport
}

func (c CharacterReportEvent) Timestamp() time.Time {
	return c.TimestampValue
}

func (c CharacterReportEvent) Summary() string {
	return fmt.Sprintf("%s Character Keyframe Updated", c.Character)
}
