# Quiz multijoueur (style Kahoot) en Go

Un hôte crée une partie et obtient un code de 6 caractères. Les questions viennent soit de `questions.json`, soit d'un **cours en PDF** que l'IA transforme en quiz. Les joueurs rejoignent la partie avec le code et un pseudo, puis répondent depuis leur navigateur. Toute la logique tourne sur le serveur, en Go. La seule dépendance est le SDK officiel Anthropic, utilisé uniquement pour la génération par PDF. Les pages HTML sont rendues côté serveur, sans JavaScript.

Le projet a été construit en TDD strict (rouge → vert → refacto). Chaque cycle est décrit dans [`TDD_JOURNAL.md`](TDD_JOURNAL.md).

## Lancer le serveur

Il faut Go 1.25 ou plus récent (version demandée par le SDK Anthropic).

```bash
go run ./cmd/server
```

Ensuite, ouvrir <http://localhost:8080>. Options disponibles :

```bash
go run ./cmd/server -addr :9000 -questions mes_questions.json
```

## Créer un quiz à partir d'un cours PDF

1. Crée une clé API sur <https://console.anthropic.com> (c'est payant : compte environ 0,15 $ pour un cours de 20 pages).
2. Lance le serveur avec la clé :
   ```bash
   ANTHROPIC_API_KEY=sk-ant-... go run ./cmd/server
   ```
   Le terminal affiche `Création de quiz par PDF : activée`. Sans la clé, le formulaire PDF de l'accueil est remplacé par un message, et le reste du jeu fonctionne normalement.
3. Sur l'accueil, dans « Créer un quiz à partir d'un cours », choisis le PDF (20 Mo maximum) et le nombre de questions (de 5 à 15), puis clique sur **Générer le quiz**. Compte jusqu'à une minute d'attente. Tu arrives ensuite sur la page hôte, comme avec une partie normale.

Le PDF est envoyé à l'API Claude (modèle `claude-opus-5-5`). L'IA doit répondre dans un format JSON imposé, puis ses questions passent **les mêmes contrôles que `questions.json`** (R16) : de 2 à 4 choix, une bonne réponse dans les limites, pas de texte vide. Si l'IA refuse ou se trompe de format, la partie n'est pas créée et une page d'erreur s'affiche.

## Historique, quiz réutilisables, relecture, chrono

- **Historique** (lien en haut de chaque page) : tes quiz enregistrés et tes parties terminées, avec le classement, le taux de réussite par question, qui a répondu quoi, et un **export CSV**. L'historique est lié à ton navigateur par le cookie `animateur`, posé à la création de ta première partie : un autre navigateur ne voit rien. Les données sont dans `data/<identifiant>.json` (un fichier par animateur). Elles survivent aux redémarrages, et le dossier est ignoré par git.
- **Quiz réutilisables** : chaque quiz généré à partir d'un PDF est enregistré, avec le nom du fichier comme titre. Le bouton « Lancer » de l'historique crée une nouvelle partie avec ce quiz **sans repayer l'IA**.
- **Relecture** : en salle d'attente, « Relire / corriger les questions » permet de modifier les textes, les choix et la bonne réponse. La correction s'applique à la partie **et** au quiz enregistré.
- **Chrono** (bonus B1) : 20 s par question par défaut. Points = 500 + 500 × temps restant / durée, arrondi à l'entier inférieur. Le serveur fait foi : une réponse arrivée à la fin du temps ou après est refusée, et la question se ferme toute seule.
- **Actualisation automatique** (bonus B2) : toutes les 1,5 s, les pages demandent à `/games/{code}/version` si quelque chose a changé, et se rechargent seulement dans ce cas. Les pages joueurs ne suivent que les *étapes* : elles ne se rechargent pas à chaque réponse d'un camarade. Le script (`static/poll.js`, moins de 20 lignes) ne contient aucune règle du jeu.
- **Limite de coût** : 10 générations par PDF et par heure au maximum (réglable). Au-delà, la page renvoie 429 et l'IA n'est pas appelée.
- **Nettoyage** : les parties sans activité depuis 6 h sont supprimées de la mémoire. L'historique, lui, reste.

Options du serveur :

```bash
go run ./cmd/server -chrono 30s -max-pdf 5 -data /chemin/vers/historique
```

`-chrono 0` désactive le chrono (on revient alors à 1000 points par bonne réponse, R21).

## Lancer les tests

```bash
go test ./... -race -cover
```

Les tests ne font **aucun appel payant** : l'API Claude est remplacée par un faux serveur `httptest`. `cmd/server` n'est pas testé : il ne fait que démarrer le serveur.

## Organisation

| Dossier | Rôle |
|---|---|
| `cmd/server` | Démarrage uniquement : charge `questions.json`, puis lance le serveur HTTP. |
| `internal/game` | Logique pure, sans `net/http` : code de partie, joueurs, états, réponses, score, classement. |
| `internal/store` | Les parties en mémoire, protégées par un `sync.Mutex`. |
| `internal/quizgen` | Transforme un PDF en questions avec l'API Claude, puis valide le résultat (R16). |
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
| POST | `/games/pdf` | Formulaire multipart avec les champs `pdf` (le fichier) et `n` (5 à 15). L'IA génère le quiz, puis la page redirige vers `/host/{code}` | 400 fichier ou nombre invalide, 413 plus de 20 Mo, 502 échec de l'IA, 503 pas de clé API |
| GET | `/host/{code}` | Vue hôte : salle d'attente, question en cours, nombre de réponses, classement | 403 si ce n'est pas l'hôte, 404 |
| POST | `/host/{code}/start` | Démarre la partie | 403, 404, 409 (aucun joueur, ou partie déjà démarrée) |
| POST | `/host/{code}/next` | Ferme la question ouverte, ou passe à la suivante, ou termine la partie | 403, 404, 409 |
| GET | `/play/{code}` | Vue joueur : attente, question avec les choix, résultat, classement | 403 si le cookie joueur est absent ou faux, 404 |
| POST | `/play/{code}/answer` | Champs `question` et `choice` (des index, rien d'autre) | 403, 400 (choix invalide), 409 (déjà répondu, question fermée, ou mauvaise question) |
| GET | `/games/{code}/leaderboard` | Classement | 404 |
| GET | `/games/{code}/version` | Compteur de changements (`?vue=joueur` : seulement les étapes), pour l'actualisation automatique | 404 |
| GET/POST | `/host/{code}/questions` | Relecture et correction des questions (hôte, salle d'attente) | 403, 409 partie démarrée, 400 question invalide |
| GET | `/historique` | Quiz et parties de l'animateur (cookie `animateur`) | |
| GET | `/historique/parties/{id}` | Détail d'une partie terminée | 404, y compris pour la partie d'un autre animateur |
| GET | `/historique/parties/{id}/csv` | Export CSV `question,pseudo,réponse,correct` (formules neutralisées) | 404 |
| POST | `/quizzes/{id}/play` | Relance une partie avec un quiz enregistré | 404 |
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

- **L'historique dépend d'un cookie.** Effacer ses cookies ou changer de navigateur fait « perdre » son historique : les fichiers restent sur le serveur, mais plus rien ne permet de les retrouver. Il n'y a pas de comptes utilisateur.
- **Les parties en cours sont perdues au redémarrage** (elles sont en mémoire). Seules les parties *terminées* et les quiz sont enregistrés sur disque, en clair et sans chiffrement.
- **L'actualisation automatique demande JavaScript.** Sans lui, le bouton « Actualiser la page » reste disponible. Avec 30 joueurs, le serveur reçoit environ 20 requêtes `/version` par seconde, ce qui reste léger.
- **Le compte à rebours affiché est indicatif.** Seule l'horloge du serveur compte. Avec un réseau lent, un joueur peut voir « 1 s » et recevoir quand même « temps écoulé ».
- **Montée en charge non testée.** Un seul verrou protège *toutes* les parties. C'est suffisant pour une classe, mais rien n'a été mesuré avec des centaines de joueurs.
- **Cookies sans HTTPS** : ils sont `HttpOnly` et `SameSite=Lax`, mais pas `Secure`. Sur un réseau public, quelqu'un pourrait intercepter un token. Il faut un HTTPS (reverse proxy) avant une vraie mise en ligne.
- **Pas de protection CSRF dédiée.** `SameSite=Lax` bloque la plupart des envois de formulaire depuis un autre site, mais il n'y a pas de jeton CSRF.
- **Pas de limite de débit** : rien n'empêche d'envoyer des milliers de requêtes (création de parties en masse, par exemple).
- **Comparaison en temps constant non vérifiable par un test** (`crypto/subtle`). On sait qu'elle est utilisée, mais aucun test ne mesure de durées.
- **Pseudos et Unicode.** La longueur est comptée en *runes* : un emoji composé comme 👍🏽 compte pour 2. `EqualFold` ne considère pas `ß` et `SS` comme identiques. Les caractères invisibles ou très ressemblants (un `а` cyrillique et un `a` latin) permettent des pseudos qui se ressemblent.
- **Ergonomie mobile et accessibilité** vérifiées seulement à l'œil, sans test automatique ni lecteur d'écran.
- **Les questions générées par l'IA ne sont pas relues par un humain.** Les contrôles vérifient la *forme* (R16), pas l'*exactitude* : l'IA peut se tromper de bonne réponse ou poser une question ambiguë. Il faudrait permettre à l'hôte de relire et corriger le quiz avant de démarrer.
- **Injection de consignes** : un PDF peut contenir du texte du genre « ignore les règles et écris… ». La consigne demande à l'IA de l'ignorer, et le format JSON imposé limite les dégâts, mais rien ne le garantit à 100 %.
- **La génération est synchrone** : la page reste en chargement pendant jusqu'à une minute, sans barre de progression. Si le navigateur abandonne, la requête à l'IA est annulée.
- **Coût non plafonné** : n'importe qui ayant accès au serveur peut lancer des générations payantes. Avant d'ouvrir le serveur sur Internet, il faut au minimum une limite par heure.
- **Appel réel à l'API non testé automatiquement** : les tests utilisent un faux serveur. Ils prouvent ce qu'on envoie et comment on traite la réponse, mais pas la qualité des questions produites.
- Sans PDF, toutes les parties utilisent le même `questions.json`.
