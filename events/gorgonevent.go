package events

import "time"

type GorgonEvent interface {
	Timestamp() time.Time
	EventType() EventType
	Summary() string
}
