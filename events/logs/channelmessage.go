package logs

import (
	"fmt"
	"time"

	"github.com/gorgprojector/logparser/events"
)

type ChannelMessage struct {
	TimestampValue time.Time
	Channel        string
	Entity         string
	Message        string
}

func (e ChannelMessage) Timestamp() time.Time {
	return e.TimestampValue
}

func (e ChannelMessage) EventType() events.EventType {
	return events.EventChannelMessage
}

func (e ChannelMessage) Summary() string {
	return fmt.Sprintf("[%s] %s: %s", e.Channel, e.Entity, e.Message)
}
