package logs

import (
	"fmt"
	"time"

	"github.com/gorgprojector/logparser/events"
)

type JSONData interface {
	Summary() string
}

type JSONLog struct {
	TimestampValue time.Time
	EventTypeValue events.EventType

	Data JSONData
}

func (e JSONLog) Timestamp() time.Time {
	return e.TimestampValue
}

func (e JSONLog) EventType() events.EventType {
	return e.EventTypeValue
}

func (e JSONLog) Summary() string {
	return fmt.Sprintf("[%s] %s", e.EventTypeValue.String(), e.Data.Summary())
}
