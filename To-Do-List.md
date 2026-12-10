# DataDex - To-do list

## 00 — Préparation
- [x] [Commun] Extraire et intégrer l'architecture ZIP
- [x] [Commun] Retirer les extensions .todo
- [x] [Commun] Initialiser les déclarations de packages Go
- [x] [Commun] Vérifier Go et les dépendances
- [x] [Commun] Configurer le dépôt Git et les accès
- [x] [Commun] Vérifier le .gitignore
- [x] [Commun] Mettre à jour le README pour Battle.net
- [x] [Commun] Confirmer l'autorisation de travailler à deux

## 01 — Conception et exploration
- [ ] [Gautier] Créer le client développeur Battle.net
- [ ] [Gautier] Tester OAuth dans Postman
- [x] [Gautier] Tester les index et détails des races
- [ ] [Gautier] Tester les index et détails des classes
- [ ] [Gautier] Tester les index et détails des familiers
- [x] [Gautier] Identifier les propriétés JSON réellement disponibles
- [x] [Mathias] Concevoir les maquettes des pages
- [x] [Mathias] Définir les routes locales
- [x] [Commun] Valider les structures et contrats de fonctions communs

## 02 — Configuration et OAuth
- [x] [Gautier] Déclarer la structure Config
- [x] [Gautier] Créer LoadConfig
- [x] [Gautier] Charger les variables d'environnement
- [x] [Gautier] Contrôler les paramètres obligatoires
- [x] [Gautier] Déclarer TokenResponse
- [x] [Gautier] Développer RequestAccessToken
- [x] [Gautier] Décoder la réponse OAuth
- [x] [Gautier] Calculer l'expiration du token
- [x] [Gautier] Développer TokenManager
- [ ] [Gautier] Développer IsTokenValid
- [x] [Gautier] Développer GetAccessToken
- [x] [Gautier] Implémenter le renouvellement automatique
- [x] [Gautier] Protéger les accès concurrents au token
- [x] [Gautier] Tester l'authentification

## 03 — Serveur HTTP et templates
- [x] [Mathias] Initialiser le serveur HTTP
- [x] [Mathias] Configurer les routes
- [x] [Mathias] Créer le système de rendu HTML
- [x] [Mathias] Créer le header commun
- [x] [Mathias] Créer le footer commun
- [x] [Mathias] Créer la page d'accueil
- [x] [Mathias] Créer la page des collections
- [x] [Mathias] Servir les ressources statiques
- [x] [Mathias] Créer les premières pages d'erreur
- [x] [Mathias] Tester les routes

## 04 — Client API
- [x] [Gautier] Configurer le client HTTP et son timeout
- [x] [Gautier] Créer ApiRequest
- [x] [Gautier] Construire les URL API
- [x] [Gautier] Ajouter namespace et locale
- [x] [Gautier] Ajouter le header Bearer
- [x] [Gautier] Contrôler les statuts HTTP
- [x] [Gautier] Gérer les erreurs réseau
- [ ] [Gautier] Gérer les réponses 401 avec un seul nouvel essai
- [ ] [Gautier] Gérer les erreurs 429 et 5xx
- [x] [Gautier] Tester le client API

## 05 — Collections
- [x] [Gautier] Déclarer ResourceReference
- [x] [Gautier] Déclarer Race et RaceIndex
- [x] [Gautier] Récupérer l'index des races
- [x] [Gautier] Récupérer les détails des races
- [x] [Gautier] Construire la collection complète des races
- [x] [Mathias] Afficher la collection des races
- [x] [Mathias] Afficher les détails d'une race depuis les données Battle.net
- [x] [Commun] Valider la première intégration API et HTML
- [ ] [Gautier] Déclarer Class et ClassIndex
- [ ] [Gautier] Récupérer les classes et leurs détails
- [ ] [Mathias] Afficher les classes et leurs détails depuis les données Battle.net
- [ ] [Gautier] Déclarer Pet et PetIndex
- [ ] [Gautier] Récupérer les familiers et leurs détails nécessaires
- [ ] [Mathias] Afficher les familiers et leurs détails depuis les données Battle.net

## 06 — Recherche et filtres
- [x] [Mathias] Créer la structure des paramètres de recherche
- [x] [Mathias] Développer NormalizeSearch
- [x] [Mathias] Développer SearchRaces
- [x] [Mathias] Rechercher sur deux propriétés
- [x] [Mathias] Créer la page de résultats
- [x] [Mathias] Définir trois propriétés filtrables pertinentes
- [x] [Mathias] Développer FilterRaces
- [x] [Mathias] Générer les options de filtrage
- [x] [Mathias] Implémenter les filtres cumulables
- [x] [Mathias] Permettre la réinitialisation des filtres
- [x] [Mathias] Gérer les résultats vides
- [x] [Mathias] Tester les combinaisons recherche et filtres
- [x] [Mathias] Brancher la recherche globale sur le catalogue Battle.net disponible (races)
- [ ] [Mathias] Étendre la recherche globale aux classes et aux familiers lorsque leurs catalogues API seront disponibles

## 07 — Cache
- [x] [Gautier] Définir la structure du cache
- [x] [Gautier] Définir le TTL
- [x] [Gautier] Ajouter la lecture du cache
- [x] [Gautier] Ajouter l'écriture du cache
- [x] [Gautier] Gérer l'expiration des données
- [x] [Gautier] Protéger les accès concurrents
- [x] [Gautier] Intégrer le cache au service de collections
- [ ] [Gautier] Vérifier les contraintes de conservation Blizzard
- [x] [Gautier] Tester le cache

## 08 — Pagination
- [ ] [Mathias] Déclarer la structure Pagination
- [ ] [Mathias] Calculer le nombre de pages
- [ ] [Mathias] Calculer les indices de début et de fin
- [ ] [Mathias] Découper les slices
- [ ] [Mathias] Ajouter les boutons précédent et suivant
- [ ] [Mathias] Ajouter le choix du nombre de ressources par page
- [ ] [Mathias] Conserver les filtres et la recherche
- [ ] [Mathias] Gérer les pages inexistantes
- [ ] [Mathias] Tester une collection volumineuse
- [ ] [Mathias] Tester les collections vides

## 09 — Favoris
- [ ] [Gautier] Déclarer Favorite
- [ ] [Gautier] Créer LoadFavorites
- [ ] [Gautier] Créer SaveFavorites
- [ ] [Gautier] Créer AddFavorite
- [ ] [Gautier] Créer RemoveFavorite
- [ ] [Gautier] Créer IsFavorite
- [ ] [Gautier] Gérer les doublons
- [ ] [Gautier] Gérer les fichiers absents et corrompus
- [ ] [Gautier] Protéger les opérations de lecture et écriture
- [ ] [Gautier] Tester la persistance après redémarrage
- [x] [Mathias] Créer les routes POST des favoris
- [ ] [Mathias] Développer les handlers fonctionnels d'ajout et de suppression
- [ ] [Mathias] Connecter les boutons de favoris aux ressources
- [x] [Mathias] Créer la page de gestion des favoris
- [ ] [Mathias] Afficher les messages de confirmation
- [ ] [Commun] Valider les favoris depuis deux navigateurs

## 10 — Médias, sécurité et design
- [ ] [Gautier] Récupérer les médias des ressources retenues
- [ ] [Gautier] Contrôler les URL externes
- [ ] [Gautier] Vérifier l'absence de secrets dans Git
- [ ] [Gautier] Sécuriser les entrées et les identifiants
- [ ] [Gautier] Contrôler les accès concurrents
- [ ] [Gautier] Vérifier les erreurs et les logs
- [ ] [Commun] Sécuriser les formulaires POST
- [x] [Mathias] Définir la palette graphique
- [x] [Mathias] Créer les composants CSS
- [ ] [Mathias] Intégrer les médias
- [x] [Mathias] Harmoniser les cartes des collections
- [x] [Mathias] Finaliser le responsive
- [x] [Mathias] Finaliser les pages d'erreur
- [x] [Mathias] Vérifier la navigation et la lisibilité

## 11 — Tests et livraison
- [x] [Gautier] Tester OAuth et son renouvellement automatique
- [x] [Gautier] Tester les interruptions de l'API
- [x] [Gautier] Tester les erreurs JSON et HTTP
- [ ] [Gautier] Tester le stockage concurrent
- [x] [Mathias] Tester toutes les routes
- [x] [Mathias] Tester la recherche
- [x] [Mathias] Tester les trois filtres cumulables
- [ ] [Mathias] Tester la pagination combinée aux filtres
- [ ] [Mathias] Tester les favoris depuis l'interface
- [ ] [Commun] Réaliser une revue croisée du code
- [ ] [Commun] Documenter les routes
- [ ] [Commun] Documenter les endpoints
- [ ] [Commun] Documenter l'architecture
- [ ] [Commun] Documenter l'installation et les variables d'environnement
- [ ] [Commun] Répondre aux quatre questions de la FAQ
- [ ] [Commun] Finaliser les mentions et la confidentialité
- [ ] [Commun] Tester depuis un clone propre
- [ ] [Commun] Vérifier chaque critère de la grille
- [ ] [Commun] Préparer la présentation au formateur

## 12 — Extensions facultatives
- [ ] [Commun] Confirmer que les exigences obligatoires sont terminées
- [ ] [Gautier] Ajouter la collection des montures si pertinent
- [ ] [Mathias] Ajouter le tri alphabétique
- [ ] [Mathias] Ajouter des statistiques
- [ ] [Commun] Démontrer le bonus OAuth au formateur