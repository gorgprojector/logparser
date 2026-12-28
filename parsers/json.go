package parsers

import (
	"encoding/json/v2"
	"fmt"
	"time"

	"github.com/gorgprojector/logparser/events"
	"github.com/gorgprojector/logparser/events/logs"
)

type jsonEventData struct {
	EventType events.EventType
	Factory   func() logs.JSONData
}

var eventTypes = map[string]jsonEventData{
	"AddItem": {
		EventType: events.EventAddItem,
		Factory:   func() logs.JSONData { return logs.AddItem{} },
	},
	"EarnedXP": {
		EventType: events.EventEarnedXP,
		Factory:   func() logs.JSONData { return logs.EarnedXP{} },
	},
	"ParagonXP": {
		EventType: events.EventParagonXP,
		Factory:   func() logs.JSONData { return logs.EarnedXP{} },
	},
	"Tip": {
		EventType: events.EventTip,
		Factory:   func() logs.JSONData { return logs.Popup{} },
	},
	"StartQuest": {
		EventType: events.EventStartQuest,
		Factory:   func() logs.JSONData { return logs.Quest{} },
	},
	"CompleteQuest": {
		EventType: events.EventCompleteQuest,
		Factory:   func() logs.JSONData { return logs.Quest{} },
	},
	"DeltaFavor": {
		EventType: events.EventDeltaFavor,
		Factory:   func() logs.JSONData { return logs.DeltaFavor{} },
	},
	"StartHangout": {
		EventType: events.EventStartHangout,
		Factory:   func() logs.JSONData { return logs.Hangout{} },
	},
	"Book": {
		EventType: events.EventBook,
		Factory:   func() logs.JSONData { return logs.Popup{} },
	},
	"RecipeUsage": {
		EventType: events.EventRecipeUsage,
		Factory:   func() logs.JSONData { return logs.RecipeUsage{} },
	},
	"Pigeon": {
		EventType: events.EventPigeon,
		Factory:   func() logs.JSONData { return logs.Popup{} },
	},
	"EntityReport": {
		EventType: events.EventEntityReport,
		Factory:   func() logs.JSONData { return logs.Popup{} },
	},
}

func parseJsonEvent(timestamp time.Time, eventName string, body string) (*events.GorgonEvent, error) {
	eventData, ok := eventTypes[eventName]
	if !ok {
		return nil, fmt.Errorf("unknown json event: '%s'", eventName)
	}

	data := eventData.Factory()
	err := json.Unmarshal([]byte(body), &data)
	if err != nil {
		return nil, err
	}

	var evt events.GorgonEvent = logs.JSONLog{
		TimestampValue: timestamp,
		EventTypeValue: eventData.EventType,
		Data:           data,
	}

	return &evt, nil
}
