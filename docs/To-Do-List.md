# DataDex - To-do list

Dernière mise à jour : 11 décembre 2026.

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
- [x] [Gautier] Créer le client développeur Battle.net
- [x] [Gautier] Vérifier OAuth avec les tests Go du client
- [x] [Gautier] Tester les index et détails des races
- [x] [Gautier] Tester les index et détails des classes
- [x] [Gautier] Tester les index et détails des familiers
- [x] [Gautier] Identifier les propriétés JSON réellement disponibles
- [x] [Mathias] Concevoir les maquettes des pages
- [x] [Mathias] Définir les routes locales
- [x] [Commun] Valider les structures et contrats de fonctions communs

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
- [x] [Mathias] Créer et styliser la page À propos avec le lien vers GitHub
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
- [x] [Gautier] Renouveler le jeton après un 401 API et effectuer un seul nouvel essai
- [x] [Gautier] Remonter les erreurs 429 et 5xx à l'appelant
- [x] [Gautier] Tester le client API

## 05 — Collections
- [x] [Gautier] Déclarer ResourceReference
- [x] [Gautier] Déclarer Race et RaceIndex
- [x] [Gautier] Récupérer l'index des races
- [x] [Gautier] Récupérer les détails des races
- [x] [Gautier] Construire la collection complète des races
- [x] [Mathias] Afficher la collection des races
- [x] [Mathias] Afficher les détails d'une race
- [x] [Mathias] Afficher le nom et l'identifiant des sorts raciaux dans la fiche d'une race
- [x] [Commun] Valider la première intégration API et HTML
- [x] [Gautier] Déclarer Class et ClassIndex
- [x] [Gautier] Récupérer les classes et leurs détails
- [x] [Mathias] Afficher les classes et leurs détails
- [x] [Gautier] Déclarer Pet et PetIndex
- [x] [Gautier] Récupérer les familiers et leurs détails nécessaires
- [x] [Mathias] Afficher les familiers et leurs détails
- [x] [Mathias] Afficher la famille, la source et les statuts utiles sur les cartes de familiers

## 06 — Recherche et filtres
- [x] [Mathias] Créer la structure des paramètres de recherche
- [x] [Mathias] Développer NormalizeSearch
- [x] [Mathias] Développer SearchRaces
- [x] [Mathias] Rechercher sur deux propriétés
- [x] [Mathias] Créer la page de résultats
- [x] [Mathias] Filtrer les races par faction, classe jouable, statut de race alliée et sélectionnabilité
- [x] [Mathias] Ajouter le filtre des races sélectionnables dans le catalogue
- [x] [Mathias] Ajouter des filtres de familiers par famille, source et statuts sans charger tout le catalogue de détails à chaque requête
- [x] [Mathias] Développer FilterRaces
- [x] [Mathias] Générer les options de filtrage
- [x] [Mathias] Implémenter les filtres cumulables
- [x] [Mathias] Permettre la réinitialisation des filtres
- [x] [Mathias] Gérer les résultats vides
- [x] [Mathias] Tester les combinaisons recherche et filtres
- [x] [Mathias] Brancher la recherche globale sur le catalogue des races
- [x] [Mathias] Étendre la recherche globale aux classes et aux familiers

## 07 — Cache
- [x] [Gautier] Définir la structure du cache
- [x] [Gautier] Définir le TTL
- [x] [Gautier] Ajouter la lecture du cache
- [x] [Gautier] Ajouter l'écriture du cache
- [x] [Gautier] Gérer l'expiration des données
- [x] [Gautier] Protéger les accès concurrents
- [x] [Gautier] Intégrer le cache au service de collections
- [x] [Gautier] Mettre en cache à la demande les détails complets des familiers pour les filtres du catalogue
- [x] [Gautier] Purger les valeurs expirées du cache et retirer les noms Blizzard du stockage des favoris
- [x] [Gautier] Tester le cache

## 08 — Pagination
- [x] [Mathias] Implémenter les fonctions de calcul, validation et découpage des pages
- [x] [Mathias] Ajouter la navigation précédent, suivant et par numéro de page
- [x] [Mathias] Ajouter le choix du nombre de ressources par page
- [x] [Mathias] Conserver les filtres et la recherche dans les liens de pagination
- [x] [Mathias] Revenir à la première page si le numéro demandé est invalide
- [x] [Mathias] Tester une collection volumineuse et les résultats vides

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
- [x] [Mathias] Créer les routes POST des favoris
- [x] [Mathias] Créer les handlers d'ajout et de suppression
- [x] [Mathias] Ajouter les boutons de favoris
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
- [x] [Mathias] Intégrer le logo World of Warcraft dans l'en-tête
- [x] [Mathias] Moderniser la typographie et les liens d'action
- [x] [Mathias] Présenter les détails d'une race avec des cartes, badges et capacités visuelles
- [x] [Mathias] Intégrer les médias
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
- [x] [Mathias] Tester toutes les routes
- [x] [Mathias] Tester le contenu de la page À propos et son lien GitHub
- [x] [Mathias] Tester la recherche
- [x] [Mathias] Tester les trois filtres cumulables
- [x] [Mathias] Tester la pagination combinée aux filtres
- [x] [Mathias] Tester le filtre des races sélectionnables et les données API des cartes de familiers
- [x] [Mathias] Tester les filtres famille, source, capturabilité, échangeabilité, mascotte de combat et faction
- [x] [Mathias] Tester les favoris depuis l'interface
- [x] [Commun] Vérifier le chargement à la demande, le cache TTL et les erreurs des filtres de familiers
- [x] [Gautier] Fournir un .env.example sans secret et documenter le contrat des services
- [x] [Gautier] Préparer une archive back-end sans identifiants ni données locales
- [x] [Commun] Raccorder le catalogue et les favoris aux handlers lors de l’intégration des branches
- [x] [Commun] Réaliser une revue croisée du code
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
