package reports

import "github.com/gorgprojector/logparser/events"

type Item struct {
	TypeID            int
	Name              string
	Rarity            events.Rarity
	StorageVault      string
	IsInInventory     bool
	StackSize         int
	Durability        float32
	Value             float32
	Slot              events.EquipSlot
	IsCrafted         bool
	IsAugmented       bool
	CraftPoints       int
	Level             int
	TransmuteCount    int
	TSysPowers        []events.AffixedPower
	Crafter           string
	PetHusbandryState string
	AttunedTo         string
}
