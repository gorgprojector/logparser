package logs

import (
	"fmt"
	"time"

	"github.com/gorgprojector/logparser/events"
)

type EnterArea struct {
	TimestampValue time.Time
	AreaName       string
}

func (e EnterArea) Timestamp() time.Time {
	return e.TimestampValue
}

func (e EnterArea) EventType() events.EventType {
	return events.EventEnterArea
}

func (e EnterArea) Summary() string {
	return fmt.Sprintf("Entered %s", e.AreaName)
}
