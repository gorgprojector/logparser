package events

type EventType int

var eventTypeMapping map[EventType]string

const (
	EventCharacterReport EventType = iota
	EventInventoryReport
	EventLogIn
	EventLogOut
	EventEnterArea
	EventStatusMessage
	EventChannelMessage
	EventAddItem
	EventEarnedXP
	EventParagonXP
	EventTip
	EventStartQuest
	EventCompleteQuest
	EventDeltaFavor
	EventStartHangout
	EventBook
	EventRecipeUsage
	EventPigeon
	EventEntityReport
)

func init() {
	eventTypeMapping = map[EventType]string{
		EventCharacterReport: "CharacterReport",
		EventInventoryReport: "InventoryReport",
		EventLogIn:           "LogIn",
		EventLogOut:          "LogOut",
		EventEnterArea:       "EnterArea",
		EventStatusMessage:   "Status",
		EventChannelMessage:  "ChannelMessage",
		EventAddItem:         "AddItem",
		EventEarnedXP:        "EarnedXP",
		EventParagonXP:       "ParagonXP",
		EventTip:             "Tip",
		EventStartQuest:      "StartQuest",
		EventCompleteQuest:   "CompleteQuest",
		EventDeltaFavor:      "DeltaFavor",
		EventStartHangout:    "StartHangout",
		EventBook:            "Book",
		EventRecipeUsage:     "RecipeUsage",
		EventPigeon:          "Pigeon",
		EventEntityReport:    "EntityReport",
	}
}

func (t EventType) String() string {
	str, ok := eventTypeMapping[t]
	if !ok {
		return "Unknown"
	}

	return str
}
