package models

// PetIndex contient les références des mascottes.
type PetIndex struct {
	Pets []ResourceReference `json:"pets"`
}

// PetType représente la famille d'une mascotte.
type PetType struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
	Name string `json:"name"`
}

// PetSource représente la méthode d'obtention
// d'une mascotte.
type PetSource struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

// PetAbility représente une capacité disponible
// pour une mascotte.
type PetAbility struct {
	Ability       ResourceReference `json:"ability"`
	Slot          int               `json:"slot"`
	RequiredLevel int               `json:"required_level"`
}

// Pet représente les informations détaillées
// d'une mascotte de World of Warcraft.
type Pet struct {
	ID                      int                `json:"id"`
	Name                    string             `json:"name"`
	Description             string             `json:"description"`
	BattlePetType           PetType            `json:"battle_pet_type"`
	Source                  PetSource          `json:"source"`
	Abilities               []PetAbility       `json:"abilities"`
	IsCapturable            bool               `json:"is_capturable"`
	IsTradable              bool               `json:"is_tradable"`
	IsBattlePet             bool               `json:"is_battlepet"`
	IsAllianceOnly          bool               `json:"is_alliance_only"`
	IsHordeOnly             bool               `json:"is_horde_only"`
	IsRandomCreatureDisplay bool               `json:"is_random_creature_display"`
	Icon                    string             `json:"icon"`
	Creature                *ResourceReference `json:"creature"`
	Media                   *MediaReference    `json:"media"`
}
