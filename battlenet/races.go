package battlenet

import (
	"DataDex/models"
	"fmt"
	"strings"
)

func (client *Client) GetRaceIndex() (models.RaceIndex, error) {
	var endpoint string = "/data/wow/playable-race/index"
	var result models.RaceIndex
	var err error = client.GetJSON(endpoint, &result)

	if err != nil {
		return models.RaceIndex{}, fmt.Errorf("Impossible de récupérer l'index des races : %w", err)
	}

	if len(result.Races) == 0 {
		return models.RaceIndex{}, fmt.Errorf("l'index des races Battle.net est vide")
	}

	var seenIDs map[int]bool = make(map[int]bool)

	for index, race := range result.Races {
		if race.ID <= 0 {
			return models.RaceIndex{}, fmt.Errorf("Identifiant de race invalide à l'index %d", index)
		}

		if strings.TrimSpace(race.Name) == "" {
			return models.RaceIndex{}, fmt.Errorf("Nom manquant pour la race d'identifiant %d", race.ID)
		}

		if seenIDs[race.ID] == true {
			return models.RaceIndex{}, fmt.Errorf("Identifiant de race dupliqué : %d", race.ID)
		}

		seenIDs[race.ID] = true
	}

	return result, nil
}

func (client *Client) GetRace(id int) (models.Race, error) {
	if id <= 0 {
		return models.Race{}, fmt.Errorf("identifiant de race invalide : %d", id)
	}

	var endpoint string = fmt.Sprintf("/data/wow/playable-race/%d", id)
	var result models.Race
	var err error = client.GetJSON(endpoint, &result)

	if err != nil {
		return models.Race{}, fmt.Errorf("impossible de récupérer la race %d : %w", id, err)
	}

	if result.ID != id {
		return models.Race{}, fmt.Errorf("identifiant de race incorrect : attendu %d, obtenu %d", id, result.ID)
	}

	if strings.TrimSpace(result.Name) == "" {
		return models.Race{}, fmt.Errorf("nom manquant pour la race %d", id)
	}

	if strings.TrimSpace(result.Faction.Type) == "" || strings.TrimSpace(result.Faction.Name) == "" {
		return models.Race{}, fmt.Errorf("faction invalide pour la race %d", id)
	}

	if strings.TrimSpace(result.GenderName.Male) == "" || strings.TrimSpace(result.GenderName.Female) == "" {
		return models.Race{}, fmt.Errorf("noms masculin ou féminin manquants pour la race %d", id)
	}

	for index, class := range result.PlayableClasses {
		if class.ID <= 0 || strings.TrimSpace(class.Name) == "" {
			return models.Race{}, fmt.Errorf("classe invalide à l'index %d pour la race %d", index, id)
		}
	}

	for index, spell := range result.RacialSpells {
		if spell.ID <= 0 || strings.TrimSpace(spell.Name) == "" {
			return models.Race{}, fmt.Errorf("sort racial invalide à l'index %d pour la race %d", index, id)
		}
	}

	return result, nil
}

func (client *Client) GetAllRaces() ([]models.Race, error) {
	var raceIndex models.RaceIndex
	var err error

	raceIndex, err = client.GetRaceIndex()

	if err != nil {
		return nil, fmt.Errorf("impossible de récupérer la liste des races : %w", err)
	}

	var races []models.Race = make([]models.Race, 0, len(raceIndex.Races))

	for _, reference := range raceIndex.Races {
		var race models.Race
		race, err = client.GetRace(reference.ID)

		if err != nil {
			return nil, fmt.Errorf("impossible de récupérer les détails de la race %d : %w", reference.ID, err)
		}

		races = append(races, race)
	}

	return races, nil
}
