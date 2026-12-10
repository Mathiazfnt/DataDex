# DataDex

DataDex est un projet Ynov réalisé par Gautier et Mathias. Il réunit les races jouables, les classes et les mascottes de World of Warcraft dans un catalogue avec des favoris partagés.

Sur `Dev_Backend`, le client Battle.net, le cache, le catalogue et les favoris fonctionnent comme services Go. `go run .` vérifie la configuration et construit ces services. Le serveur et les pages sont développés sur `main`, où le raccordement aux services reste à faire.

## Installation locale

Depuis la racine du dépôt, avec Go 1.27.1 ou une version compatible avec `go.mod` :

```powershell
Copy-Item .env.example .env
```

Cette commande sert à la première installation. Si ton fichier `.env` existe déjà, utilise-le. Renseigne tes identifiants Battle.net dans `BATTLENET_CLIENT_ID` et `BATTLENET_CLIENT_SECRET`. Le port par défaut est `6069`. Garde `.env` local et exclus-le des ZIP de remise.

```powershell
go build ./...
go run .
```

Une sortie normale de `go run .` sur `Dev_Backend` confirme l’initialisation. Le premier appel au catalogue déclenche l’authentification Battle.net.

## Vérifications

```powershell
$env:DATADEX_INTEGRATION_TEST = '0'
go vet ./...
go test ./... -race -count=1
go test ./... -short -cover -count=1
```

Les tests locaux utilisent des identifiants factices, des serveurs HTTP locaux et des fichiers temporaires. Sur Windows, `-race` requiert un compilateur C compatible CGO. La procédure de validation auprès de Blizzard figure dans la documentation.

- [Architecture, API, cache, favoris et raccordement des routes](docs/backend.md)
- [Répartition des tâches et avancement](To-Do-List.md)
