# DataDex

Projet Ynov réalisé en collaboration avec gauhthierh.

*DataDex est une application Go de consultation de ressources de World of Warcraft. Le catalogue et les pages de détails des races, ainsi que la recherche globale, utilisent le client Battle.net et l'API Game Data. La recherche porte actuellement sur les races, leurs factions et leurs classes jouables.

## Prérequis

- Go 1.27.1 ou une version compatible avec celle déclarée dans `go.mod`.
- Des identifiants API Blizzard.

## Configuration

Créez un fichier `.env` à la racine du dépôt :

```dotenv
BATTLENET_CLIENT_ID=votre_client_id
BATTLENET_CLIENT_SECRET=votre_client_secret
```

Le serveur charge ce fichier au démarrage et en a besoin pour accéder à Battle.net. Les identifiants se créent dans le portail développeur Blizzard. Ne partagez pas le fichier `.env` et ne l'envoyez pas sur Git : il est ignoré par le dépôt.

La configuration utilise l'API Europe, le namespace `static-eu`, la locale `fr_FR` et un cache de 30 minutes. Le serveur écoute actuellement sur le port `6069`.

## Lancer l'application

Depuis la racine du dépôt :

```powershell
go run .
```

Puis ouvrez [http://localhost:6069](http://localhost:6069).

## Tests

Les tests unitaires et simulés n'appellent pas réellement Battle.net :

```powershell
go test ./...
```

Pour lancer les tests d'intégration Battle.net après avoir configuré `.env`, activez-les dans PowerShell :

```powershell
$env:DATADEX_INTEGRATION_TEST = "1"
go test ./battlenet -run Integration
Remove-Item Env:DATADEX_INTEGRATION_TEST
```

Les autres collections et fonctionnalités, notamment les classes, les familiers et les favoris persistants, ne sont pas encore toutes reliées à l'API.
