package reports

import (
	"fmt"
	"time"

	"github.com/gorgprojector/logparser/events"
)

type InventoryReportEvent struct {
	Character      string
	ServerName     string
	TimestampValue time.Time `json:"Timestamp"`
	Report         string
	ReportVersion  int
	Items          []Item
}

func (r InventoryReportEvent) EventType() events.EventType {
	return events.EventInventoryReport
}

func (r InventoryReportEvent) Timestamp() time.Time {
	return r.TimestampValue
}

func (r InventoryReportEvent) Summary() string {
	return fmt.Sprintf("%s Inventory Keyframe Updated", r.Character)
}
