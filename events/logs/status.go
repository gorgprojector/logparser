package logs

import (
	"fmt"
	"time"

	"github.com/gorgprojector/logparser/events"
)

type StatusMessage struct {
	TimestampValue time.Time
	Message        string
}

func (e StatusMessage) Timestamp() time.Time {
	return e.TimestampValue
}

func (e StatusMessage) EventType() events.EventType {
	return events.EventStatusMessage
}

func (e StatusMessage) Summary() string {
	return fmt.Sprintf("Status: %s", e.Message)
}
