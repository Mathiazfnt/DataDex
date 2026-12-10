package models

import "strconv"

const (
	parPageParDefaut = 20
	numeroPageDefaut = 1
)

var valeursAutoriseesParPage = []int{10, 20, 30, 50}

// CalculerNombrePages renvoie le nombre de pages nécessaires.
func CalculerNombrePages(nbTotal, nbParPage int) int {
	if nbTotal <= 0 || nbParPage <= 0 {
		return 0
	}
	nombrePages := nbTotal / nbParPage
	if nbTotal%nbParPage != 0 {
		nombrePages++
	}
	return nombrePages
}

// ValiderParPage renvoie une valeur autorisée, ou la valeur par défaut.
func ValiderParPage(valeur string) int {
	entier, err := strconv.Atoi(valeur)
	if err != nil {
		return parPageParDefaut
	}
	for _, valeurAutorisee := range valeursAutoriseesParPage {
		if valeurAutorisee == entier {
			return entier
		}
	}
	return parPageParDefaut
}

// ValeursAutoriseesParPage renvoie une copie des tailles de page disponibles.
func ValeursAutoriseesParPage() []int {
	return append([]int(nil), valeursAutoriseesParPage...)
}

// ValiderPage renvoie le numéro demandé s'il existe, ou le numéro par défaut.
func ValiderPage(valeur string, nbTotalPages int) int {
	entier, err := strconv.Atoi(valeur)
	if err != nil {
		return numeroPageDefaut
	}
	if entier >= 1 && entier <= nbTotalPages {
		return entier
	}
	return numeroPageDefaut
}

// DecouperPage renvoie les éléments correspondant à la page demandée.
func DecouperPage[T any](liste []T, numeroPage, nbParPage int) []T {
	if numeroPage < 1 || nbParPage < 1 {
		return nil
	}

	debut := (numeroPage - 1) * nbParPage
	if debut >= len(liste) {
		return nil
	}
	fin := min(len(liste), debut+nbParPage)
	return liste[debut:fin]
}
