# Documentation back-end de DataDex

## Configuration et démarrage

Exécuter les commandes depuis la racine du projet. `config.LoadConfig()` lit le fichier `.env` dans le répertoire courant. Une variable déjà définie dans le processus garde la priorité sur la valeur du fichier. L’absence de `.env` ou d’un identifiant obligatoire fait échouer le démarrage.

| Paramètre | Valeur ou rôle |
|---|---|
| `BATTLENET_CLIENT_ID` | Identifiant du client Battle.net, obligatoire |
| `BATTLENET_CLIENT_SECRET` | Secret du client Battle.net, obligatoire |
| `PORT` | Port compris entre 1 et 65535, par défaut `6069` |
| URL OAuth | `https://oauth.battle.net/token` |
| URL API | `https://eu.api.blizzard.com` |
| Namespace | `static-eu` |
| Langue | `fr_FR` |
| Cache | 30 minutes |

Le format de `.env` est `CLÉ=valeur`. Les lignes vides et les commentaires qui commencent par `#` sont ignorés. Sur `Dev_Backend`, le port est validé mais aucun serveur n’écoute encore. Le chemin des favoris est relatif à la racine depuis laquelle le programme est lancé.

## Organisation du code

| Élément | Rôle |
|---|---|
| `main.go` et `config/` | Charger la configuration, puis construire le client, le catalogue et le service favoris |
| `battlenet/` | Obtenir le jeton OAuth, appeler l’API et valider les réponses |
| `models/` | Représenter les références, les ressources détaillées, les médias et les favoris |
| `cache/` | Réutiliser les résultats mémoire et coordonner les chargements |
| `services/` | Fournir les opérations métier du catalogue et des favoris |
| `storage/` et `data/` | Conserver les favoris dans un fichier JSON |
| `routes/`, `handlers/`, `templates/` et `static/` | Gérer les requêtes locales et l’interface dans la branche `main` |

## OAuth et appels Battle.net

Le client obtient un jeton avec le flux OAuth 2.0 Client Credentials. Il envoie les identifiants via Basic Auth à l’URL OAuth, avec un délai de 10 secondes. Le gestionnaire réutilise le jeton jusqu’à sa fenêtre de renouvellement, au plus 30 secondes avant l’expiration et au plus la moitié de sa durée de vie.

Les requêtes API utilisent le jeton Bearer, ajoutent le namespace et la langue, bloquent les redirections et limitent les réponses JSON à 8 Mio. Le délai est de 15 secondes par requête API.

- Au premier `401` de l’API, le client invalide le jeton refusé et ferme la réponse. Il obtient un jeton valide et rejoue la même requête une seule fois.
- Si plusieurs requêtes ont utilisé le même jeton, elles peuvent réutiliser le nouveau jeton obtenu par une autre requête. Un refus tardif de l’ancien jeton ne l’invalide pas.
- Un second `401` met fin à l’appel et invalide le jeton pour les appels suivants. Si OAuth échoue pendant le renouvellement, l’erreur est remontée sans deuxième appel API.
- Les autres statuts, dont `429` et `5xx`, sont remontés à l’appelant. Les erreurs réseau ou de décodage sont également remontées.

| Données | Index | Détail | Média |
|---|---|---|---|
| Races | `/data/wow/playable-race/index` | `/data/wow/playable-race/{id}` | — |
| Classes | `/data/wow/playable-class/index` | `/data/wow/playable-class/{id}` | `/data/wow/media/playable-class/{id}` |
| Mascottes | `/data/wow/pet/index` | `/data/wow/pet/{id}` | `/data/wow/media/pet/{id}` |

## Catalogue et cache

Créer un `CatalogService` avec `services.NewCatalogService(client, cfg.CacheTTL)`, puis partager cette instance entre les handlers.

| Besoin | Méthodes | Résultat |
|---|---|---|
| Races | `GetRaces()`, `GetRace(id)` | Collections ou détails `models.Race` |
| Classes | `GetClasses()`, `GetClass(id)` | Collections ou détails `models.Class` |
| Index mascottes | `GetPets()`, `GetPetIndex()`, `GetPetReference(id)` | Références avec ID et nom |
| Détail mascotte | `GetPet(id)` | `models.Pet`, avec données détaillées et champs facultatifs |
| Médias | `GetClassMedia(id)`, `GetPetMedia(id)` | `models.Media`, à lire avec `ImageURL()` pour l’affichage |

Les races et classes sont chargées sous forme de collections détaillées mises en cache. Les détails et médias des mascottes sont chargés à la demande. Pour filtrer les mascottes sur la famille ou la capturabilité, il faut une source qui couvre ces champs sur toute la collection à filtrer. `GetPets()` suffit pour rechercher par nom ou paginer les références.

Les appels du catalogue renvoient des copies indépendantes des données en cache. Les caches indexés ont une capacité maximale et évincent les entrées dans l’ordre d’insertion. Les méthodes `InvalidateRaces`, `InvalidateClasses`, `InvalidatePets`, `InvalidateMedia` et `InvalidateAll` permettent de les vider explicitement. `errors.Is(err, services.ErrResourceNotFound)` permet de distinguer un identifiant absent du catalogue d’un échec API.

La validation des médias exige une URL HTTPS absolue sans identifiants intégrés. `ImageURL()` peut renvoyer une chaîne vide. Prévoir un affichage sans image dans ce cas.

## Favoris et persistance

Créer `storage.NewFavoriteStore("data/favorites.json")`, puis `services.NewFavoriteService(catalog, store)`. Partager le même store entre les handlers d’un processus, car le verrou appartient à son instance.

| Opération | Méthode |
|---|---|
| Lister tous les favoris ou ceux d’une catégorie | `List()`, `ListByType(type)` |
| Vérifier la présence d’un favori | `Contains(type, id)` |
| Ajouter une ressource existante | `Add(type, id)` |
| Supprimer un favori | `Remove(type, id)` |

Un favori est identifié par le couple type et ID. Les valeurs de type acceptées sont `race`, `class` et `pet`. L’ajout récupère le nom depuis le catalogue. Le JSON enregistre le type, l’ID, le nom et la date d’ajout UTC. Ajouter un doublon ou supprimer une entrée absente réussit sans modifier le fichier.

Le fichier est créé au premier ajout. S’il manque, la liste est vide. En cas de JSON corrompu, le stockage renvoie une erreur et conserve le fichier. Les écritures passent par un fichier temporaire avant son remplacement. La taille maximale du fichier est de 4 Mio. Les favoris sont partagés entre les navigateurs qui utilisent le même serveur. Le service peut lister ou supprimer des favoris quand Battle.net est indisponible.

Le TTL en mémoire règle la fraîcheur des données servies. La purge physique du cache et l’actualisation des noms Blizzard persistés dans les favoris restent à définir avant la livraison.

## Routes locales et raccordement avec Mathias

Les routes ci-dessous sont définies sur `main`. Les handlers de cette branche doivent recevoir les instances du catalogue et du service favoris lors de la fusion dans `main.go`.

| Fonction | Routes locales |
|---|---|
| Accueil, collections et informations | `/`, `/collections`, `/about`, `/privacy` |
| Catalogues et détails | `/races`, `/classes`, `/pets` et `/{collection}/{id}` |
| Recherche | `/search?q=...` |
| Favoris | `/favorites`, `POST /favorites/add`, `POST /favorites/remove` |
| Ressources statiques | `/static/` |

Le branchement doit alimenter recherche et filtres avec les collections, adapter les types de présentation et relier les formulaires aux opérations du service favoris. Utiliser le port issu de `cfg.Port` au démarrage du serveur. Traiter séparément un identifiant invalide, une ressource absente et une panne en amont. Vérifier ensuite les pages de détail, la pagination, les erreurs, les formulaires et la persistance depuis deux navigateurs.

## Tests et dépannage

| Vérification | Commande depuis la racine |
|---|---|
| Compiler | `go build ./...` |
| Analyse Go | `go vet ./...` |
| Suite locale complète avec concurrence | `go test ./... -race -count=1` |
| Couverture locale rapide | `go test ./... -short -cover -count=1` |
| Tests ciblés sur le `401` | `go test ./battlenet -race -run Unauthorized -count=1` |

Conserver `DATADEX_INTEGRATION_TEST=0` pour les vérifications locales. Le mode court ignore le test de délai OAuth et ne remplace pas ce réglage pour tous les tests distants. La suite locale vérifie notamment le premier refus suivi d’un succès, le double refus, les erreurs au renouvellement, les refus simultanés, la persistance et les erreurs de l’API simulée.

Pour lancer volontairement les tests d’intégration auprès de Blizzard avec un `.env` privé et valide :

```powershell
$env:DATADEX_INTEGRATION_TEST = '1'
try {
    go test ./battlenet -run '^TestBattleNet.*Integration$' -v -count=1
} finally {
    Remove-Item Env:DATADEX_INTEGRATION_TEST
}
```

- Si `.env` est introuvable, vérifier le dossier courant et copier `.env.example` lors de la première installation.
- En cas d’erreur OAuth, vérifier les identifiants du client et le statut retourné. Si la seconde tentative API échoue, vérifier le statut final pour distinguer une erreur d’authentification d’une indisponibilité du service.
- En cas de fichier favoris corrompu, conserver une copie du JSON et corriger son contenu avant de relancer les écritures.
