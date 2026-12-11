# DataDex — Fetch & Show

DataDex est une application web Go réalisée dans le cadre d’un projet Ynov. Elle permet d’explorer des données de World of Warcraft récupérées depuis l’API officielle Battle.net, puis de retrouver les ressources intéressantes dans une liste de favoris partagée.

## Fonctionnalités

- Catalogues et fiches détaillées des races, classes et familiers.
- Recherche et filtres calculés côté serveur en Go, sans utiliser les fonctions de recherche ou de filtrage de l’API.
- Pagination configurable (10, 20, 30 ou 50 résultats par page).
- Favoris ajoutés et supprimés depuis les catalogues ou les fiches ; ils sont conservés dans `data/favorites.json`.
- Images de classes et de familiers lorsqu’un média valide est disponible.
- Pages d’accueil, collections, recherche, favoris, À propos et confidentialité.

Les favoris sont communs aux visiteurs du même serveur : aucun compte utilisateur n’est requis.

## Prérequis

- Go 1.27.1 ou une version compatible avec `go.mod`.
- Un identifiant client et un secret API Battle.net.

Le projet n’utilise que la bibliothèque standard de Go et les templates HTML/CSS intégrés au dépôt.

## Installation et lancement

Depuis la racine du dépôt, crée le fichier de configuration lors de la première installation :

```powershell
Copy-Item .env.example .env
```

Renseigne ensuite tes identifiants dans `.env` :

```dotenv
BATTLENET_CLIENT_ID=votre_client_id
BATTLENET_CLIENT_SECRET=votre_client_secret
PORT=6069
```

`PORT` est facultatif et vaut `6069` par défaut. Ne partage pas `.env` et ne le commite pas : il est exclu par `.gitignore`.

Compile et démarre l’application :

```powershell
go build ./...
go run .
```

Ouvre ensuite <http://localhost:6069> par défaut. Si `PORT` est modifié, remplace `6069` par la valeur configurée. Les paramètres Battle.net sont l’API Europe, le namespace `static-eu`, la locale `fr_FR` et un cache de 30 minutes.

## Routes locales

| Méthode | Route | Description |
|---|---|---|
| `GET` | `/` | Page d’accueil |
| `GET` | `/collections` | Accès aux collections |
| `GET` | `/races` | Catalogue des races, filtres et pagination |
| `GET` | `/races/detail/{id}` | Fiche d’une race |
| `GET` | `/classes` | Catalogue des classes, filtres et pagination |
| `GET` | `/classes/detail/{id}` | Fiche d’une classe |
| `GET` | `/pets` | Catalogue des familiers, filtres et pagination |
| `GET` | `/pets/detail/{id}` | Fiche d’un familier |
| `GET` | `/search?q=...` | Recherche globale parmi les races, classes et familiers |
| `GET` | `/favorites` | Liste des favoris |
| `POST` | `/favorites/add` | Ajout d’un favori (`type`, `id`, `return_to`) |
| `POST` | `/favorites/remove` | Suppression d’un favori (`type`, `id`, `return_to`) |
| `GET` | `/about` | Présentation du projet |
| `GET` | `/privacy` | Informations de confidentialité |
| `GET` | `/static/...` | Ressources CSS et images |

Les fiches de ressources acceptent aussi les routes courtes `/races/{id}`, `/classes/{id}` et `/pets/{id}`.

### Paramètres de recherche et de filtres

- **Races** : `q`, `faction`, `class`, `allied`, `selectable`.
- **Classes** : `q`, `resource`, `specialization`.
- **Familiers** : `q`, `family`, `source`, `capturable`, `tradable`, `battle_pet`, `faction`.
- **Recherche globale** : `q`.

Les catalogues acceptent aussi `page` et `per_page`. Les détails complets des familiers nécessaires aux filtres avancés sont chargés à la demande puis mis en cache ; le premier filtre avancé peut donc prendre plus de temps.

## API Battle.net utilisée

Le client récupère un jeton OAuth 2.0 avec le flux *Client Credentials*, puis effectue des requêtes REST JSON vers `https://eu.api.blizzard.com`. Le jeton est utilisé uniquement côté serveur et renouvelé automatiquement lorsqu’il est refusé.

| Ressource | Endpoint | Utilisation |
|---|---|---|
| Index des races | `/data/wow/playable-race/index` | Références des races jouables |
| Détail d’une race | `/data/wow/playable-race/{id}` | Faction, noms, classes jouables et sorts raciaux |
| Index des classes | `/data/wow/playable-class/index` | Références des classes |
| Détail d’une classe | `/data/wow/playable-class/{id}` | Ressource et spécialisations |
| Média d’une classe | `/data/wow/media/playable-class/{id}` | Illustrations de classe |
| Index des familiers | `/data/wow/pet/index` | Références des familiers |
| Détail d’un familier | `/data/wow/pet/{id}` | Famille, source, capacités et statuts |
| Média d’un familier | `/data/wow/media/pet/{id}` | Illustrations de familier |

Les requêtes de données utilisent le namespace `static-eu` et la locale `fr_FR`. Les erreurs réseau, JSON et HTTP sont remontées par l’application ; une réponse `401` entraîne une seule tentative de renouvellement du jeton.

## Structure principale

- `main.go` : configuration, construction des services et démarrage HTTP.
- `battlenet/` : OAuth, appels Battle.net et gestion des erreurs.
- `cache/` : cache en mémoire avec TTL.
- `config/` : chargement du fichier `.env`.
- `handlers/` : gestion des routes et rendu des pages.
- `models/` : structures de données.
- `routes/` : enregistrement des routes HTTP.
- `services/` : catalogue, recherche, filtres et favoris.
- `storage/` : persistance JSON des favoris.
- `templates/` et `static/` : interface HTML et ressources.

## Vérifications

Depuis la racine du dépôt :

```powershell
go test ./...
go vet ./...
go build ./...
```

Les tests d’intégration Battle.net sont optionnels et nécessitent un fichier `.env` valide :

```powershell
$env:DATADEX_INTEGRATION_TEST = "1"
go test ./battlenet -run Integration
Remove-Item Env:DATADEX_INTEGRATION_TEST
```

## Documentation complémentaire

- [Architecture, services, cache et persistance des favoris](docs/backend.md)
- [Suivi des tâches](docs/To-Do-List.md)
