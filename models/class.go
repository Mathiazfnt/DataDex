package models

// ClassIndex contient les références des classes.
type ClassIndex struct {
	Classes []ResourceReference `json:"classes"`
}

// Class représente une classe de World of Warcraft.
type Class struct {
	ID              int                 `json:"id"`
	Name            string              `json:"name"`
	GenderName      GenderName          `json:"gender_name"`
	PowerType       *ResourceReference  `json:"power_type"`
	Specializations []ResourceReference `json:"specializations"`
	Media           *MediaReference     `json:"media"`
}
