package models

type RaceIndex struct {
	Races []ResourceReference `json:"races"`
}

type Faction struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

type GenderName struct {
	Male   string `json:"male"`
	Female string `json:"female"`
}

type Race struct {
	ID              int                 `json:"id"`
	Name            string              `json:"name"`
	GenderName      GenderName          `json:"gender_name"`
	Faction         Faction             `json:"faction"`
	IsSelectable    bool                `json:"is_selectable"`
	IsAlliedRace    bool                `json:"is_allied_race"`
	PlayableClasses []ResourceReference `json:"playable_classes"`
	RacialSpells    []ResourceReference `json:"racial_spells"`
}
