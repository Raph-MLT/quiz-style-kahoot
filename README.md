# Quiz multijoueur (style Kahoot) en Go

Un hôte crée une partie et obtient un code de 6 caractères. Les joueurs la rejoignent avec ce code et un pseudo, puis répondent aux questions depuis leur navigateur. Toute la logique tourne sur le serveur (Go, bibliothèque standard uniquement). Les pages HTML sont rendues côté serveur, sans JavaScript.

Le projet a été construit en TDD strict (rouge → vert → refacto). Chaque cycle est décrit dans [`TDD_JOURNAL.md`](TDD_JOURNAL.md).

## Lancer le serveur

Il faut Go 1.22 ou plus récent.

```bash
go run ./cmd/server
```

Ensuite, ouvrir <http://localhost:8080>. Options disponibles :

```bash
go run ./cmd/server -addr :9000 -questions mes_questions.json
```

## Lancer les tests

```bash
go test ./... -race -cover
```

Couverture au moment du MVP : `internal/game` 96,2 %, `internal/store` 96,6 %, `internal/web` 93,9 %. `cmd/server` n'est pas testé : il ne fait que démarrer le serveur.

## Organisation

| Dossier | Rôle |
|---|---|
| `cmd/server` | Démarrage uniquement : charge `questions.json`, puis lance le serveur HTTP. |
| `internal/game` | Logique pure, sans `net/http` : code de partie, joueurs, états, réponses, score, classement. |
| `internal/store` | Les parties en mémoire, protégées par un `sync.Mutex`. |
| `internal/web` | Handlers HTTP, templates `html/template`, CSS. Aucune règle métier. |
| `questions.json` | Les questions du quiz. |

## Format de `questions.json`

```json
[
  {"text": "Combien font 7 × 8 ?", "choices": ["54", "56", "64", "48"], "answer": 1}
]
```

`answer` est l'index de la bonne réponse, en comptant à partir de 0. Une question a de 2 à 4 choix. Tout fichier invalide est refusé au démarrage, avec un message qui indique la question en cause, par exemple `question 2 : 1 choix (il en faut 2 à 4)`.

## Routes

| Méthode | Route | Rôle | Erreurs |
|---|---|---|---|
| GET | `/` | Accueil avec les formulaires « Créer » et « Rejoindre » | |
| POST | `/games` | Crée une partie, pose le cookie `host_<CODE>`, puis redirige (303) vers `/host/{code}` | |
| POST | `/join` | Champs `code` et `pseudo`. Pose le cookie `player_<CODE>`, puis redirige vers `/play/{code}` | 404 partie inconnue, 400 pseudo invalide, 409 pseudo pris ou partie déjà commencée |
| GET | `/host/{code}` | Vue hôte : salle d'attente, question en cours, nombre de réponses, classement | 403 si ce n'est pas l'hôte, 404 |
| POST | `/host/{code}/start` | Démarre la partie | 403, 404, 409 (aucun joueur, ou partie déjà démarrée) |
| POST | `/host/{code}/next` | Ferme la question ouverte, ou passe à la suivante, ou termine la partie | 403, 404, 409 |
| GET | `/play/{code}` | Vue joueur : attente, question avec les choix, résultat, classement | 403 si le cookie joueur est absent ou faux, 404 |
| POST | `/play/{code}/answer` | Champs `question` et `choice` (des index, rien d'autre) | 403, 400 (choix invalide), 409 (déjà répondu, question fermée, ou mauvaise question) |
| GET | `/games/{code}/leaderboard` | Classement | 404 |
| GET | `/static/style.css` | Feuille de style | |

Chaque erreur affiche aussi une page HTML lisible, avec un lien vers l'accueil.

## Scénario de test manuel (1 hôte + 3 joueurs)

Pour avoir 4 identités différentes, il faut 4 « navigateurs » qui ne partagent pas leurs cookies : par exemple une fenêtre normale, une fenêtre privée, un autre navigateur et un téléphone. Pour tester depuis un téléphone sur le même Wi-Fi, utiliser `http://<IP-de-ton-PC>:8080`.

Les pages ne s'actualisent pas toutes seules dans le MVP. Clique sur **« Actualiser la page »** (ou appuie sur F5) pour voir ce qui a changé.

1. **Démarrage.** Lance `go run ./cmd/server`. Le terminal doit afficher `Quiz : 5 questions, écoute sur :8080`.
2. **Hôte (fenêtre A).** Ouvre <http://localhost:8080> et clique sur **Créer une partie**. → La page hôte affiche un code de 6 caractères sans `0 O 1 I L`, et « Personne pour l'instant ».
3. **Démarrer trop tôt.** Clique sur **Démarrer la partie** alors que personne n'a rejoint. → La page « Oups » affiche « impossible de démarrer : aucun joueur ». Reviens en arrière.
4. **Joueur 1 (fenêtre B).** Entre le code **en minuscules et avec des espaces autour**, et le pseudo `Raph`. → La page « En attente du démarrage… » s'affiche avec Raph dans la liste.
5. **Pseudo pris (fenêtre C).** Entre le code et le pseudo `RAPH`. → La page d'erreur affiche « pseudo déjà pris ». Recommence avec `Léa`. → C'est accepté.
6. **Pseudo invalide (fenêtre D).** Entre un pseudo de 21 caractères, puis un pseudo fait seulement d'espaces. → Les deux sont refusés (« pseudo invalide »). Recommence avec `Zoé`. → C'est accepté.
7. **Code inconnu.** Dans n'importe quelle fenêtre, entre le code `ZZZZZZ`. → La page affiche « partie introuvable ».
8. **Un joueur ne peut pas piloter.** Dans la fenêtre B (Raph), va sur `http://localhost:8080/host/<CODE>`. → La page affiche « action réservée à l'hôte ».
9. **Démarrer (A).** Actualise la page : les 3 joueurs sont listés. Clique sur **Démarrer la partie**. → La question 1/5 s'affiche, avec « 0 / 3 réponses ». **La bonne réponse n'est affichée nulle part.**
10. **Répondre (B, C).** Actualise les pages de B et C. Raph clique sur la bonne réponse, Léa sur une mauvaise. → Chacun voit « Réponse envoyée : … ». Pour vérifier qu'une deuxième réponse est refusée, reviens en arrière avec le navigateur et clique sur un autre choix. → La page d'erreur affiche « tu as déjà répondu ».
11. **Fermeture automatique (D).** Zoé répond. → La question se ferme toute seule. Actualise A, B, C et D : chacun voit « Bonne réponse : … », son résultat (« Bravo » ou « Raté ») et le classement (Raph 1000, Léa 0, Zoé 0 ou 1000).
12. **Fermeture par l'hôte.** Sur A, clique sur **Question suivante**. Seul Raph répond. Sur A, clique sur **Fermer la question**. → Léa et Zoé, qui n'ont pas répondu, voient « Tu n'as pas répondu » et gardent leurs points.
13. **Réponse en retard.** Après la fermeture, dans la fenêtre de Léa, reviens en arrière avec le navigateur et clique sur un choix. → La page affiche « aucune question ouverte ».
14. **Fin.** Continue jusqu'à la question 5. Après la dernière fermeture, le bouton devient **Voir le classement final**. → Toutes les fenêtres affichent « Partie terminée : classement final ». Les ex æquo ont le même rang, et le rang suivant saute (1, 2, 2, 4).
15. **Rejoindre trop tard.** Une fois la partie démarrée, essaie de la rejoindre avec un nouveau pseudo. → La page affiche « la partie a déjà commencé ».
16. **Page classement publique.** Ouvre `http://localhost:8080/games/<CODE>/leaderboard`. → Le classement s'affiche.

Si une étape ne donne pas le résultat attendu, note son numéro et ce que tu as vu.

## Limites connues

Les tests prouvent que les règles écrites sont respectées. **Ils ne prouvent pas que l'application est parfaite.** Voici en particulier ce qu'ils ne prouvent pas :

- **Pas d'actualisation automatique** (MVP) : il faut actualiser les pages à la main. C'est prévu dans le bonus B2.
- **Pas de chronomètre** (bonus B1). Si un joueur ne répond jamais, l'hôte doit fermer la question lui-même.
- **Les données sont perdues au redémarrage** : tout est en mémoire. Les parties terminées ne sont jamais supprimées, donc la mémoire grossit avec le temps.
- **Montée en charge non testée.** Un seul verrou protège *toutes* les parties. C'est suffisant pour une classe, mais rien n'a été mesuré avec des centaines de joueurs.
- **Cookies sans HTTPS** : ils sont `HttpOnly` et `SameSite=Lax`, mais pas `Secure`. Sur un réseau public, quelqu'un pourrait intercepter un token. Il faut un HTTPS (reverse proxy) avant une vraie mise en ligne.
- **Pas de protection CSRF dédiée.** `SameSite=Lax` bloque la plupart des envois de formulaire depuis un autre site, mais il n'y a pas de jeton CSRF.
- **Pas de limite de débit** : rien n'empêche d'envoyer des milliers de requêtes (création de parties en masse, par exemple).
- **Comparaison en temps constant non vérifiable par un test** (`crypto/subtle`). On sait qu'elle est utilisée, mais aucun test ne mesure de durées.
- **Pseudos et Unicode.** La longueur est comptée en *runes* : un emoji composé comme 👍🏽 compte pour 2. `EqualFold` ne considère pas `ß` et `SS` comme identiques. Les caractères invisibles ou très ressemblants (un `а` cyrillique et un `a` latin) permettent des pseudos qui se ressemblent.
- **Ergonomie mobile et accessibilité** vérifiées seulement à l'œil, sans test automatique ni lecteur d'écran.
- **Un seul quiz** par serveur : toutes les parties utilisent le même `questions.json`.
