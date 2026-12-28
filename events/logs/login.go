package logs

import (
	"fmt"
	"time"

	"github.com/gorgprojector/logparser/events"
)

type LogIn struct {
	Character      string
	ServerName     string
	TimeZoneOffset time.Duration
	TimestampValue time.Time
}

func (e LogIn) Timestamp() time.Time {
	return e.TimestampValue
}

func (e LogIn) EventType() events.EventType {
	return events.EventLogIn
}

func (e LogIn) Summary() string {
	adjustedTimestamp := e.TimestampValue.UTC().Add(e.TimeZoneOffset)
	return fmt.Sprintf("[%s] Logged Into %s. Server Time: %s", e.Character, e.ServerName, adjustedTimestamp.Format("03:04PM"))
}
