package models

// ResourceReference représente une référence vers
// une ressource Battle.net identifiée par son ID.
type ResourceReference struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// MediaReference représente le média associé
// à une ressource Battle.net.
type MediaReference struct {
	ID int `json:"id"`
}
