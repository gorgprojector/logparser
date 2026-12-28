package logs

import (
	"time"

	"github.com/gorgprojector/logparser/events"
)

type LogOut struct {
	TimestampValue time.Time
}

func (e LogOut) Timestamp() time.Time {
	return e.TimestampValue
}

func (e LogOut) EventType() events.EventType {
	return events.EventLogOut
}

func (e LogOut) Summary() string {
	return "Logged Out"
}
