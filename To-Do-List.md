# DataDex - To-do list

Les cases de Gautier reflètent les fonctions disponibles sur `Dev_Backend` et leurs vérifications locales. Les essais auprès de Blizzard et le raccordement à `main` sont suivis séparément.

## 00 — Préparation
- [ ] [Commun] Extraire et intégrer l'architecture ZIP
- [ ] [Commun] Retirer les extensions .todo
- [x] [Commun] Initialiser les déclarations de packages Go
- [x] [Commun] Vérifier Go et les dépendances
- [ ] [Commun] Configurer le dépôt Git et les accès
- [x] [Commun] Vérifier le .gitignore
- [x] [Commun] Mettre à jour le README pour Battle.net
- [ ] [Commun] Confirmer l'autorisation de travailler à deux

## 01 — Conception et exploration
- [x] [Gautier] Créer le client développeur Battle.net
- [x] [Gautier] Valider OAuth auprès de Battle.net avec le client Go
- [x] [Gautier] Tester les index et détails des races
- [x] [Gautier] Tester les index et détails des classes
- [x] [Gautier] Tester les index et détails des familiers
- [x] [Gautier] Valider les champs JSON sur des réponses Blizzard et traiter les mascottes sans nom
- [ ] [Mathias] Concevoir les maquettes des pages
- [ ] [Mathias] Définir les routes locales
- [ ] [Commun] Valider les structures et contrats de fonctions communs

Les huit tests d’intégration Battle.net ont passé le 10 décembre 2026. OAuth a été vérifié avec la suite Go et le client développeur existant.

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
- [x] [Gautier] Vérifier la validité du jeton avant sa réutilisation dans TokenManager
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
- [x] [Gautier] Centraliser les requêtes API dans GetJSON
- [x] [Gautier] Construire les URL API
- [x] [Gautier] Ajouter namespace et locale
- [x] [Gautier] Ajouter le header Bearer
- [x] [Gautier] Contrôler les statuts HTTP
- [x] [Gautier] Gérer les erreurs réseau
- [x] [Gautier] Renouveler le jeton après un 401 API et effectuer un seul nouvel essai
- [x] [Gautier] Remonter les erreurs 429 et 5xx à l'appelant
- [x] [Gautier] Tester le client API

## 05 — Collections
- [x] [Gautier] Déclarer ResourceReference
- [x] [Gautier] Déclarer Race et RaceIndex
- [x] [Gautier] Récupérer l'index des races
- [x] [Gautier] Récupérer les détails des races
- [x] [Gautier] Construire la collection complète des races
- [ ] [Mathias] Afficher la collection des races
- [ ] [Mathias] Afficher les détails d'une race
- [ ] [Commun] Valider la première intégration API et HTML
- [x] [Gautier] Déclarer Class et ClassIndex
- [x] [Gautier] Récupérer les classes et leurs détails
- [ ] [Mathias] Afficher les classes et leurs détails
- [x] [Gautier] Déclarer Pet et PetIndex
- [x] [Gautier] Récupérer les familiers et leurs détails nécessaires
- [ ] [Mathias] Afficher les familiers et leurs détails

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
- [x] [Mathias] Étendre la recherche aux races, classes et familiers du catalogue de démonstration

## 07 — Cache
- [x] [Gautier] Définir la structure du cache
- [x] [Gautier] Définir le TTL
- [x] [Gautier] Ajouter la lecture du cache
- [x] [Gautier] Ajouter l'écriture du cache
- [x] [Gautier] Gérer l'expiration des données
- [x] [Gautier] Protéger les accès concurrents
- [x] [Gautier] Intégrer le cache au service de collections
- [x] [Gautier] Purger les valeurs expirées du cache et retirer les noms Blizzard du stockage des favoris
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
- [x] [Gautier] Déclarer Favorite
- [x] [Gautier] Lire les favoris depuis le fichier JSON avec List
- [x] [Gautier] Enregistrer les favoris via un fichier temporaire puis remplacer le fichier principal
- [x] [Gautier] Ajouter avec Add après validation de la ressource dans le catalogue
- [x] [Gautier] Supprimer avec Remove
- [x] [Gautier] Vérifier la présence avec Contains
- [x] [Gautier] Gérer les doublons
- [x] [Gautier] Gérer les fichiers absents et corrompus
- [x] [Gautier] Protéger les opérations de lecture et écriture
- [x] [Gautier] Tester la persistance après redémarrage
- [ ] [Mathias] Créer les routes POST des favoris
- [ ] [Mathias] Créer les handlers d'ajout et de suppression
- [ ] [Mathias] Ajouter les boutons de favoris
- [x] [Mathias] Créer la page de gestion des favoris
- [ ] [Mathias] Afficher les messages de confirmation
- [ ] [Commun] Valider les favoris depuis deux navigateurs

## 10 — Médias, sécurité et design
- [x] [Gautier] Récupérer les médias des ressources retenues
- [x] [Gautier] Valider les URL de médias HTTPS sans identifiants intégrés
- [x] [Gautier] Vérifier que le fichier .env est ignoré et absent de l'historique Git local
- [x] [Gautier] Sécuriser les entrées et les identifiants
- [x] [Gautier] Contrôler les accès concurrents
- [x] [Gautier] Vérifier les erreurs et les logs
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
- [x] [Gautier] Tester le succès après 401, le double refus, l’échec OAuth et les 401 concurrents
- [x] [Gautier] Tester les interruptions de l'API
- [x] [Gautier] Tester les erreurs JSON et HTTP
- [x] [Gautier] Tester le stockage concurrent
- [ ] [Mathias] Tester toutes les routes
- [ ] [Mathias] Tester la recherche
- [ ] [Mathias] Tester les trois filtres cumulables
- [ ] [Mathias] Tester la pagination combinée aux filtres
- [ ] [Mathias] Tester les favoris depuis l'interface
- [x] [Gautier] Fournir un .env.example sans secret et documenter le contrat des services
- [x] [Gautier] Préparer une archive back-end sans identifiants ni données locales
- [ ] [Commun] Raccorder le catalogue et les favoris aux handlers lors de l’intégration des branches
- [ ] [Commun] Réaliser une revue croisée du code
- [x] [Commun] Documenter les routes définies sur main
- [x] [Commun] Documenter les endpoints
- [x] [Commun] Documenter l'architecture
- [x] [Commun] Documenter l'installation et les variables d'environnement
- [ ] [Commun] Répondre aux quatre questions de la FAQ
- [ ] [Commun] Finaliser les mentions et la confidentialité
- [ ] [Commun] Tester depuis un clone propre
- [ ] [Commun] Vérifier chaque critère de la grille
- [ ] [Commun] Préparer la présentation au formateur

## 12 — Extensions facultatives
- [ ] [Commun] Confirmer que les exigences obligatoires sont terminées
- [ ] [Gautier, facultatif] Ajouter les montures si le binôme les retient pour une version ultérieure
- [ ] [Mathias] Ajouter le tri alphabétique
- [ ] [Mathias] Ajouter des statistiques
- [ ] [Commun] Démontrer le bonus OAuth au formateur
