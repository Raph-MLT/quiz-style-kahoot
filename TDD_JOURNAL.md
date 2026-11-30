# Journal TDD

## Décisions prises au départ
- Un commit par phase : `test:` (rouge), `feat:` (vert), `refactor:`.
- `questions.json` est à la racine du module (pas dans `quiz/quiz/`).
- Erreurs de R18 : `ErrNoOpenQuestion`, `ErrWrongQuestion`, `ErrInvalidChoice`, `ErrUnknownPlayer`.
- `/next` : si la question est ouverte, il la ferme. Si elle est fermée, il passe à la suivante, ou à `Finished` après la dernière.

## Étape 0 : setup
- Go 1.24.7, module `quiz`, arborescence créée, `git init`.
- Test bidon `TestSetup` (vérifie 1 + 1 = 2) : vert. Sert seulement à prouver que `go test` fonctionne. Il sera supprimé au cycle R1.

## Cycle R1 : code de partie
- **Tests** : `TestNewCode_R1_FixedBytes` (6 cas), `TestCodeAlphabet_R1_NoAmbiguousChars`, `TestNewCode_R1_CryptoRand`, `TestNewCode_R1_SourceFails` (3 cas).
- **🔴 Rouge** : le stub renvoyait `"", nil`. Exemples d'échecs : `NewCode = "", want "234567"`, `len(codeAlphabet) = 0, want 31`, `err = nil, want une erreur`.
- **🟢 Vert** : `NewCode(r io.Reader)` lit 6 octets avec `io.ReadFull` et transforme chacun en `codeAlphabet[octet % 31]`. Le test bidon `TestSetup` a été supprimé.
- **🔵 Refacto** : le `6` écrit en dur est devenu la constante `codeLength`.

## Cycle R2 : code unique
- **Décision** : 11 essais au maximum (10 collisions puis un dernier essai), choisi par l'utilisateur.
- **Tests** : `TestUniqueCode_R2` (4 cas : 0, 1, 10 et 11 collisions, avec comptage des appels à `exists`), `TestUniqueCode_R2_SourceFails`.
- **🔴 Rouge** : le stub renvoyait `"", nil`. Exemples d'échecs : `UniqueCode = "", want "CCCCCC"`, `exists appelé 0 fois, want 11`.
- **🟢 Vert** : une boucle d'au plus 11 tours qui appelle `NewCode` et renvoie le premier code libre, sinon `ErrTooManyCollisions`.
- **🔵 Refacto** : le `11` écrit en dur est devenu la constante `maxCodeAttempts`.

## Cycle R4 : nouvelle partie en Lobby
- **Décision** : la valeur 0 de `State` veut dire « inconnu », pour qu'une partie vide (valeur zéro) ne soit jamais en `Lobby` par accident.
- **Test** : `TestNewGame_R4` (état, code, nombre de joueurs).
- **🔴 Rouge** : `State() = 0, want 1`, `Code() = "", want "AB3X9K"`, `PlayerCount() = -1, want 0`.
- **🟢 Vert** : la struct `Game {code, state}`, et `NewGame` qui met l'état à `Lobby`. `PlayerCount` renvoie 0 en dur, en attendant R5.
- **🔵 Refacto** : la méthode `State.String()` rend les messages d'échec lisibles.

## ✅ Test de mutation : groupe « création » (R1, R2, R4)
| Mutation | Test qui rougit |
|---|---|
| `'0'` remplace `'2'` dans l'alphabet | `TestNewCode_R1_FixedBytes` (`"034567"`, want `"234567"`) |
| `% 30` au lieu de `% 31` | `TestNewCode_R1_FixedBytes` (`"222222"`, want `"ZZZZZZ"`) |
| 10 essais au lieu de 11 | `TestUniqueCode_R2` (`exists appelé 10 fois, want 11`) |
| `!exists` → `exists` | `TestUniqueCode_R2` (`exists appelé 11 fois, want 1`) |
| nouvelle partie en état inconnu | `TestNewGame_R4` (`State() = inconnu, want Lobby`) |

Les 5 mutations ont été détectées, et le code a été restauré avec `git checkout`.

## Cycle R5 : rejoindre (côté game)
- **Décision** : `ErrGameNotFound` sera testé dans le store (étape 2), parce que seul le store connaît la liste des parties. `Join(pseudo, source)` renvoie déjà un token, pour éviter de modifier ce test au cycle R10.
- **Tests** : `TestJoin_R5` (1 joueur, 2 joueurs dans l'ordre), `TestJoin_R5_GamesAreIndependent`.
- **🔴 Rouge** : `PlayerCount() = 0, want 1`, `Players() = [], want ["Raph"]`. Le cas « B reste à 0 » passait déjà au rouge : c'est normal, il protège contre une régression.
- **🟢 Vert** : un champ `players []string`, dans lequel `Join` fait un `append`.
- **🔵 Refacto** : rien. Défaut noté : `Players()` expose la slice interne (une correction demande d'abord un test).

## Cycle R5 bis : Players renvoie une copie
- **Test** : `TestPlayers_R5_ReturnsCopy` (on modifie la liste reçue, la partie ne doit pas changer).
- **🔴 Rouge** : `Players() = ["Pirate"], want ["Raph"]`.
- **🟢 Vert** : `slices.Clone(g.players)`.
- **🔵 Refacto** : rien.

## Cycle R6 : normaliser le code
- **Décision** : seuls les espaces **autour** sont retirés (`"ab 3x9k"` → `"AB 3X9K"`).
- **Test** : `TestNormalizeCode_R6` (7 cas).
- **🔴 Rouge** : le stub renvoyait `"?"`, donc les 7 cas étaient rouges, par exemple `NormalizeCode(" ab3x9k ") = "?", want "AB3X9K"`.
- **🟢 Vert** : `strings.ToUpper(strings.TrimSpace(code))`.
- **🔵 Refacto** : rien.

## Cycle R7 : validation du pseudo
- **Décision** : la longueur est comptée en caractères (`utf8.RuneCountInString`), pas en octets (`len("é")` vaut 2).
- **Test** : `TestJoin_R7_PseudoValidation` (12 cas). Chaque cas part d'une partie qui contient déjà « Zoé », pour vérifier qu'un refus ne change pas la liste.
- **🔴 Rouge** : 7 cas rouges, par exemple `Players() = ["Zoé" "  Raph  "], want ["Zoé" "Raph"]` et `Join("") err = <nil>, want stub`. Les 5 cas « accepté sans nettoyage » passaient déjà.
- **🟢 Vert** : `strings.TrimSpace`, puis un refus si le nombre de runes est < 1 ou > 20.
- **🔵 Refacto** : les constantes `minPseudoLen` et `maxPseudoLen`.

## Cycle R8 : pseudo unique sans tenir compte de la casse
- **Test** : `TestJoin_R8_PseudoTaken` (8 cas : identique, minuscules, majuscules, nettoyé avant comparaison, accent en majuscule, doublon pas en 1re position, 2 pseudos différents).
- **🔴 Rouge** : 6 cas de doublon rouges, par exemple `Join("raph") err = <nil>` et `Players() = ["Raph" "raph"], want ["Raph"]`.
- **🟢 Vert** : une boucle sur les joueurs avec `strings.EqualFold`, placée après le nettoyage.
- **🔵 Refacto** : la fonction d'aide de test `newGameWith(t, pseudos...)` remplace le code de préparation répété dans R7 et R8. Aucune assertion n'a été modifiée.

## Cycle R10 : token joueur
- **Décision** : R9 est reporté après R13, pour qu'il utilise le vrai `Start` au lieu de modifier un champ privé. Le token fait 16 octets de la source, en hexadécimal (32 caractères).
- **Tests** : `TestJoin_R10_TokenFromSource` (valeur calculée à la main), `TestJoin_R10_TokensAreDistinct`, `TestJoin_R10_SourceFails` (joueur non ajouté), `TestJoin_R10_ValidationBeforeToken` (la source en panne n'est pas lue si le pseudo est refusé).
- **🔴 Rouge** : `token = "", want "000102…0f"`, `err = <nil>, want errBoom`, `Players() = ["Zoé" "Raph"], want ["Zoé"]`. `ValidationBeforeToken` passait déjà (il protège l'ordre des opérations).
- **🟢 Vert** : `io.ReadFull` lit 16 octets, puis `hex.EncodeToString`, et le joueur est ajouté seulement après.
- **🔵 Refacto** : la fonction `newToken(src)` et la constante `tokenBytes`, réutilisables pour le token hôte (R3).

## Cycle R12 + R15 : transitions d'état
- **⚠️ Changement de signature (accepté par l'utilisateur)** : `NewGame(code, hostToken, questions)`. Dans les tests, seuls les **appels** ont changé, aucune assertion.
- **Décision** : l'état « Question » s'appelle `QuestionOpen` en Go (sinon il entrerait en conflit avec la struct `Question`). Il s'affiche « Question ».
- **Test** : `TestTransitions_R12_R15` (11 cas : les 5 transitions valides, une partie à 1 question, et 5 transitions interdites qui ne doivent changer ni l'état ni le n° de question).
- **🔴 Rouge** : 11 cas rouges, par exemple `State() = Lobby, want Question` et `start : err = <nil>, want stub`.
- **🟢 Vert** : `Start` (seulement depuis Lobby), et `Next` avec un `switch` (Question → fermée → suivante ou Finished).
- **🔵 Refacto** : les erreurs sont regroupées dans un seul bloc `var (...)` en haut de `game.go`.

## Cycle R13 : démarrer sans joueur
- **Test** : `TestStart_R13_NoPlayers` (0 joueur, un refus puis un joueur qui rejoint, 1 joueur).
- **🔴 Rouge** : `Start err = <nil>, want ErrNoPlayers`, `State() = Question, want Lobby`.
- **🟢 Vert** : `if len(g.players) == 0 { return ErrNoPlayers }` dans `Start`, après le contrôle d'état.
- **🔵 Refacto** : rien (seulement l'étiquette `// R13` sur l'erreur).

## Cycle R14 : seul l'hôte pilote la partie
- **Décisions** : le token est vérifié **avant** l'état (un non-hôte n'apprend rien sur la partie). Un token hôte vide n'autorise personne. La comparaison utilise `crypto/subtle.ConstantTimeCompare` (protection contre les attaques par mesure du temps, que les tests ne peuvent pas vérifier).
- **Test** : `TestHostOnly_R14` (8 cas : token vide, faux, token d'un joueur, bon token en majuscules, Next sur question ouverte, fermée ou partie terminée, partie avec un token hôte vide). Chaque cas vérifie aussi que l'état et le n° de question n'ont pas changé.
- **🔴 Rouge** : 8 cas rouges, par exemple `start("pirate") err = <nil>` et `CurrentQuestion() = 1, want 0`.
- **🟢 Vert** : la méthode `isHost(token)`, appelée en premier dans `Start` et `Next`.
- **🔵 Refacto** : la fonction d'aide de test `act(g, action, token)` remplace le code répété dans R12 et R14. Aucune assertion n'a été modifiée.

## Cycle R9 : rejoindre seulement en Lobby
- **Décision** : l'état est vérifié en premier (avant le pseudo et la source aléatoire).
- **Test** : `TestJoin_R9_OnlyInLobby` (Question, QuestionClosed, Finished, pseudo invalide en Question, source en panne en Question, Lobby après un Start refusé).
- **🔴 Rouge** : `Join err = <nil>`, `Players() = ["Raph" "Léa"], want ["Raph"]`, `Join err = pseudo invalide…, want ErrGameAlreadyStarted`.
- **🟢 Vert** : `if g.state != Lobby { return "", ErrGameAlreadyStarted }` au début de `Join`.
- **🔵 Refacto** : rien.

## ✅ Test de mutation : groupes « rejoindre » (R5 à R10) et « déroulement » (R12 à R15)
| Mutation | Test qui rougit |
|---|---|
| Join n'ajoute pas le joueur | `TestJoin_R5` |
| pas de `TrimSpace` | `TestJoin_R7_PseudoValidation` |
| maximum 21 au lieu de 20 | `TestJoin_R7_PseudoValidation` |
| `len` (octets) au lieu des runes | `TestJoin_R7_PseudoValidation` (cas « 20 é ») |
| comparaison sensible à la casse | `TestJoin_R8_PseudoTaken` |
| contrôle d'état de Join supprimé | `TestJoin_R9_OnlyInLobby` |
| source lue avant la validation | `TestJoin_R10_ValidationBeforeToken` |
| Start accepté depuis tout état | `TestTransitions_R12_R15` |
| `== 0` devient `< 0` | `TestStart_R13_NoPlayers` |
| token hôte vide accepté | `TestHostOnly_R14` |
| `isHost` toujours vrai | `TestHostOnly_R14` |
| `len-1` devient `len-2` | `TestTransitions_R12_R15` |

**Leçon** : au premier essai, 3 mutations étaient « rouges » seulement parce que le code **ne compilait plus** (un import inutilisé, ou un `sed` qui touchait la mauvaise fonction). Ce n'est pas une détection. Le script de mutation signale maintenant les échecs de compilation, et les 3 mutations ont été réécrites pour compiler. Les 12 mutations sont toutes détectées par un vrai test.

## Cycle R16 : chargement des questions
- **Décisions** : le format est `[{"text", "choices", "answer"}]`. `answer` est lu comme `*int`, ce qui permet de distinguer « absent » de « 0 ». Les champs inconnus sont refusés (`DisallowUnknownFields`), pour qu'une faute de frappe comme `"anwser"` soit signalée. Chaque message contient le numéro de la question (à partir de 1).
- **Tests** : `TestLoadQuestions_R16_Valid`, `TestLoadQuestions_R16_Invalid` (13 cas : JSON cassé, `[]`, `null`, 0, 1 ou 5 choix, bonne réponse -1, = nombre de choix ou absente, texte vide, choix vide, erreur dans la 2e question, champ mal orthographié), `TestLoadQuestions_R16_Limits` (2 et 4 choix), `TestQuestionsFile_R16_IsValid` (le vrai fichier).
- **🔴 Rouge** : le stub renvoyait `nil, nil`, donc tous les cas étaient rouges. Le test du vrai fichier était rouge avec `no such file`.
- **🟢 Vert** : un décodage JSON, puis une validation dans l'ordre texte → nombre de choix → choix vides → bonne réponse. Création de `questions.json` (5 questions).
- **🔵 Refacto** : les constantes `minChoices` et `maxChoices`.

## Refacto préparatoire : struct player
- `players []string` devient `[]*player{pseudo, token, answers}`, sans changer le comportement. Tous les tests sont restés verts.

## Cycle R17 + R18 : envoyer une réponse
- **Décision** : ordre des contrôles : joueur → question ouverte → n° de question → n° de choix.
- **Test** : `TestAnswer_R17_R18` (15 cas, dont le token vide, le token hôte, une réponse en retard, une question future, un n° négatif, et les limites de choix sur 2 et 3 choix). Chaque cas vérifie aussi `AnswerCount`.
- **🔴 Rouge** : `Answer err = <nil>`, `AnswerCount() = -1`.
- **🟢 Vert** : `Answer`, `playerByToken` et `AnswerCount`.
- **🔵 Refacto** : `sameToken()`, partagé avec `isHost` (comparaison en temps constant, token vide jamais valide).

## Cycle R19 : une seule réponse
- **Test** : `TestAnswer_R19_OnlyOnce` (2e réponse différente ou identique, un refus qui ne compte pas, une réponse par question et non par partie, `AnswerOf` d'un inconnu).
- **🔴 Rouge** : `2e réponse err = <nil>`, `AnswerOf = (-1, true)`.
- **🟢 Vert** : `if _, done := p.answers[question]; done { return ErrAlreadyAnswered }`, et `AnswerOf`.
- **🔵 Refacto** : rien. (Le « score inchangé » est vérifié au cycle R21.)

## Cycle R20 : fermeture automatique
- **Test** : `TestAnswer_R20_AutoClose` (1 réponse sur 2, 2 sur 2, un seul joueur, un refus du dernier joueur, Next après fermeture auto, dernière question, fermeture par l'hôte).
- **🔴 Rouge** : `State() = Question, want QuestionClosed`, `AnswerCount() sur n°1 = 1, want 0`.
- **🟢 Vert** : après l'enregistrement d'une réponse, `if AnswerCount() == len(players) { state = QuestionClosed }`.
- **🔵 Refacto** : rien.

## Cycle R21 : points
- **Décision (sécurité)** : une réponse ne compte dans le score qu'une fois sa question **fermée**. Sinon, un joueur qui verrait son score monter devinerait la bonne réponse.
- **Tests** : `TestPoints_R21`, `TestScores_R21` (6 cas, dont « pas de réponse » et « jamais négatif »), `TestScores_R21_SecondAnswerIgnored` (R19 : une 2e réponse ne change pas le score), `TestScores_R21_HiddenWhileOpen`.
- **🔴 Rouge** : `Points(true) = -1`, `score de Raph = 0, want 2000`, `score après fermeture = 0, want 1000`.
- **🟢 Vert** : `Points`, et `Scores` qui ne compte que les questions où `isClosed(q)` est vrai.
- **🔵 Refacto** : la constante `pointsCorrect`.

## Cycle R22 + R23 + R24 : classement
- **Tests** : `TestRank_R22_R23` (7 cas, chacun répété 20 fois parce qu'une map Go n'a pas d'ordre : le classement doit être identique à chaque fois), `TestLeaderboard_R24`.
- **🔴 Rouge** : le stub renvoyait `nil`.
- **🟢 Vert** : `sort.Slice` (score ↓, puis `ToLower(pseudo)` ↑), puis le calcul des rangs : même score que le précédent → même rang, sinon rang = position + 1.
- **🔵 Refacto** : rien.

## ✅ Test de mutation : groupes « questions », « réponses », « score » et « classement »
16 mutations, toutes détectées par un vrai test (aucun simple échec de compilation) : joueur inconnu accepté, question fermée acceptée, n° de question non vérifié, `>=` → `>` sur le choix, 2e réponse acceptée, fermeture auto supprimée ou déclenchée dès la 1re réponse, score compté pendant la question, mauvaise réponse = 1000, tri croissant, égalité sensible à la casse, rangs denses (1, 2, 2, 3), pas de rang partagé, bonne réponse absente acceptée, champs inconnus acceptés, 5 choix acceptés.

## Étape 2 : store (R2, R3, R5, R6, R11)
- **Décisions** : un seul `sync.Mutex` pour tout le store. `With(code, fn)` exécute `fn` verrou pris, ce qui garde `internal/game` pur (sans verrou). Create lit 6 octets de code, puis 16 octets de token hôte, dans la même source injectable. `NewToken` est devenu public (refacto).
- **Tests** : `TestCreate_R1_R3_R4` (code et token calculés à la main), `TestCreate_R2_Collision`, `TestCreate_R2_TooManyCollisions`, `TestCreate_R3_HostToken`, `TestJoin_R5_R6`, `TestWith_R5_NotFound`, `TestJoin_R11_ConcurrentSamePseudo` (50 goroutines, 1 seule réussite), `TestJoin_R11_ConcurrentDistinct` (50 joueurs, aucun perdu), `TestCreate_R11_ConcurrentCodesUnique`.
- **🔴 Rouge** : le stub renvoyait des valeurs vides, donc tous les tests étaient rouges.
- **🟢 Vert** : `Store{mu, games, rnd}`, avec `Create`, `Join`, `With` et `Count`.
- **🔵 Refacto** : rien.
- **✅ Mutations** : collisions ignorées, code non normalisé, token hôte vide → rouges. **Verrou de `With` supprimé → 10 `DATA RACE` détectées par `-race`.**

## Lecture pour les pages (game)
- **Tests** : `TestRevealedAnswer` (la bonne réponse est révélée **seulement** quand la question est fermée), `TestCurrentQuestionText` (une copie des choix), `TestPseudoOf`.
- **🔴 Rouge** : `RevealedAnswer() = (0, true), want (0, false)`. **🟢 Vert** : `view.go`. **🔵 Refacto** : rien.

## Étape 3 : web (httptest)
- **Décisions** : un cookie par partie (`host_<CODE>`, `player_<CODE>`), `HttpOnly` et `SameSite=Lax`. Les erreurs métier sont traduites en codes HTTP par `statusFor`, avec une page d'erreur lisible. Templates et CSS sont embarqués (`embed`). `IsHost` est devenu public pour que la page hôte vérifie le cookie.
- **Tests** : `TestHome`, `TestCreateGame_R1_R3_R4`, `TestJoin_HTTP` (404, 400, 409, code normalisé, partie démarrée), `TestHostRoutes_R14`, `TestStart_R13_HTTP`, `TestAnswerHiddenUntilClosed`, `TestAnswer_HTTP`, `TestLeaderboard_HTTP`, `TestPseudoIsEscaped` (XSS), `TestPlayView_Forbidden`, `TestStaticCSS`.
- **🔴 Rouge** : le stub renvoyait 404 partout.
- **🟢 Vert** : `handlers.go`, 6 templates et `style.css`. Il restait 2 échecs : (1) mon template joueur coupait « Bonne réponse : » par une balise : **correction du template** ; (2) `html/template` écrit `+` en `&#43;`. **⚠️ Le test `TestAnswerHiddenUntilClosed` a été modifié avec l'accord de l'utilisateur** : `html.UnescapeString` est appliqué avant la recherche. Texte attendu et assertion inchangés.
- **✅ Mutations web** (10) : vue hôte sans contrôle, statut 403 → 500, statut 409 → 500, cookie non `HttpOnly`, cookie hôte non posé, réponse affichée pendant la question dans `host.html`, mauvaise « bonne réponse » → rouges. **Une mutation a survécu** (« identité du joueur vérifiée après le formulaire ») : **test ajouté** (pas de cookie + formulaire invalide → 403), et il rougit avec la mutation. Une autre mutation a montré que le champ `page.Revealed` n'était jamais utilisé : **supprimé** (refacto).
- **Essai réel** : serveur lancé, partie complète jouée avec `curl` (création, join, doublon 409, joueur → start 403, réponses, 2e réponse 409, fermeture auto, classement final).

## Couverture finale du MVP
`internal/game` 96,2 % · `internal/store` 96,6 % · `internal/web` 93,9 % · `go vet` et `gofmt` propres · `go test ./... -race` vert.

## Fonctionnalité : quiz à partir d'un cours PDF
- **Décisions de l'utilisateur** : le SDK officiel Go est la seule dépendance (il demande Go 1.25), la clé API passe par la variable `ANTHROPIC_API_KEY`, l'hôte choisit de 5 à 15 questions, et on fait la fonctionnalité avant le test manuel du MVP.
- **Refacto préparatoire** : `ValidateQuestions` est extrait de `LoadQuestions`. Les questions de l'IA passent ainsi exactement par les mêmes contrôles (R16). Tous les tests sont restés verts.
- **quizgen 🔴/🟢** : `TestGenerate_Request` (modèle `claude-opus-5-5`, PDF en base64 dans un bloc `document`, « exactement N questions », `output_config.format` en `json_schema`, `fallbacks: "default"` et le beta correspondant), `TestGenerate_Questions` (n exact, coupé à n), `TestGenerate_Errors` (R16 non respecté, aucune question, refus, `max_tokens`, texte qui n'est pas du JSON, erreur 500). L'API est un **faux serveur `httptest`** : aucun appel payant.
- **web 🔴/🟢** : `TestHome_PDFForm`, `TestCreateFromPDF_OK` (l'IA reçoit le fichier exact et n, et la partie contient les questions générées), `TestCreateFromPDF_BadInput` (pas un PDF, fichier vide ou absent, n = 4 / 16 / illisible / absent → 400, **l'IA n'est pas appelée**), `TestCreateFromPDF_TooBig` (413), `TestCreateFromPDF_GeneratorFails` (502, aucune partie), `TestCreateFromPDF_Disabled` (503).
- **✅ Mutations** (7) : pas de contrôle « %PDF- », n = 16 accepté, partie créée malgré l'échec de l'IA, questions de l'IA non validées, refus ignoré, pas de coupe à n → rouges. **« Pas de `MaxBytesReader` » a survécu** (le 413 restait correct grâce au 2e contrôle, mais le serveur lisait tout l'envoi). **Test ajouté** : `TestCreateFromPDF_StopsReadingHugeUpload`, qui compte les octets lus pendant l'envoi de 40 Mo. Il rougit avec la mutation (41 943 415 octets lus).
- **Test ajouté après coup** : `TestValidateQuestions_R16`. Il était vert dès le départ, puisque le code venait de la refacto. Il a été ajouté parce que la couverture de `game` était tombée à 92,7 %.
- **Non testé** : un vrai appel à l'API, puisqu'il faudrait une clé et que ce serait payant.

## Historique, relecture, B1, B2, limite de coût, nettoyage
- **Décisions de l'utilisateur** : historique = parties terminées + quiz réutilisables + détail par question, stockage en **fichiers JSON** (écart assumé avec « pas de base de données »), visible seulement par l'animateur (cookie), B2 par polling d'une version.
- **game 🔴/🟢** : `TestVersion_B2`, `TestVersion_B2_Answer`, `TestStageVersion_B2` (une réponse ne recharge pas les autres joueurs), `TestReport_H3` (nil avant la fin), `TestSetQuestions_H2`, `TestQuestions_H2` (seulement l'hôte, en salle d'attente, copie).
- **B1 🔴/🟢** : `TestTimer_B1_Points` (t = 0 → 1000, 10 s → 750, 15 s → 625, 19 s → 525, juste avant la fin → 500, réponse fausse → 0), `TestTimer_B1_TimeUp` (pile à la fin → refusée), `TestTimer_B1_Tick`, `TestTimer_B1_RestartsEachQuestion` (875), `TestTimer_B1_TimeLeft`. Le chrono est **optionnel** (`WithTimer`) : sans lui, R21 (1000) reste vrai et aucun test du MVP n'a changé.
- **store 🔴/🟢** : `TestWith_B1_TimerTicks`, `TestPrune`.
- **history 🔴/🟢** : `TestQuizzes_H1` (redémarrage, ordre, isolation entre animateurs), `TestUpdateQuiz_H2`, `TestGames_H1`, `TestBadOwner` (« ../../etc/passwd » refusé, aucun fichier créé), `TestCorruptedFile` (fichier abîmé **jamais écrasé**), `TestConcurrentSaves`.
- **web 🔴/🟢** : `TestOwnerCookie_H1`, `TestHistory_H1_H3`, `TestHistoryCSV_H3` (CSV exact écrit à la main, `=1+1` neutralisé), `TestQuizLibrary_H1` (relance sans rappeler l'IA), `TestEditQuestions_H2`, `TestVersionEndpoint_B2`, `TestRateLimit_C1`, `TestTimerDisplay_B1`. Tous les tests web ont été verts au premier essai après l'implémentation.
- **✅ Mutations** (13, toutes détectées) : CSV sans neutralisation, limite `>=` → `>`, bonne réponse mal recalculée en relecture, historique d'un autre animateur visible, partie non enregistrée, version joueur = version hôte, chrono « pile à la fin » accepté, points sans le temps, identifiant non vérifié, fichier abîmé écrasé, pas de `Tick` dans `With`. Au premier essai, 3 mutations ne compilaient pas : elles ont été réécrites.
- **Essai réel dans Chromium** : l'hôte voit arriver les joueurs **sans recharger** ; les joueurs passent à la question **sans recharger** ; la correction faite en relecture se retrouve dans la partie et le CSV ; le fichier JSON est bien créé.

## Tableau règle → tests
| Règle | Tests |
|---|---|
| R1 | `TestNewCode_R1_FixedBytes`, `TestCodeAlphabet_R1_NoAmbiguousChars`, `TestNewCode_R1_CryptoRand`, `TestNewCode_R1_SourceFails` |
| R2 | `TestUniqueCode_R2`, `TestUniqueCode_R2_SourceFails`, `TestCreate_R2_Collision`, `TestCreate_R2_TooManyCollisions`, `TestCreate_R11_ConcurrentCodesUnique` |
| R3 | `TestCreate_R1_R3_R4`, `TestCreate_R3_HostToken`, `TestHostOnly_R14` |
| R4 | `TestNewGame_R4`, `TestCreate_R1_R3_R4` |
| R5 | `TestJoin_R5`, `TestJoin_R5_GamesAreIndependent`, `TestPlayers_R5_ReturnsCopy` `TestJoin_R5_R6`, `TestWith_R5_NotFound` |
| R6 | `TestNormalizeCode_R6`, `TestJoin_R5_R6` |
| R7 | `TestJoin_R7_PseudoValidation` |
| R8 | `TestJoin_R8_PseudoTaken` |
| R10 | `TestJoin_R10_TokenFromSource`, `TestJoin_R10_TokensAreDistinct`, `TestJoin_R10_SourceFails`, `TestJoin_R10_ValidationBeforeToken` |
| R12 | `TestTransitions_R12_R15` |
| R15 | `TestTransitions_R12_R15` (cas « R15 : … ») |
| R13 | `TestStart_R13_NoPlayers` |
| R14 | `TestHostOnly_R14` |
| R9 | `TestJoin_R9_OnlyInLobby` |
| R16 | `TestValidateQuestions_R16`, `TestLoadQuestions_R16_Valid`, `TestLoadQuestions_R16_Invalid`, `TestLoadQuestions_R16_Limits`, `TestQuestionsFile_R16_IsValid` |
| R17 | `TestAnswer_R17_R18` (cas « R17 ») |
| R18 | `TestAnswer_R17_R18` (cas « R18 ») |
| R19 | `TestAnswer_R19_OnlyOnce` |
| R20 | `TestAnswer_R20_AutoClose`, `TestTransitions_R12_R15` (fermeture par l'hôte) |
| R21 | `TestPoints_R21`, `TestScores_R21`, `TestScores_R21_SecondAnswerIgnored`, `TestScores_R21_HiddenWhileOpen` |
| R22 | `TestRank_R22_R23` (cas « R22 ») |
| R23 | `TestRank_R22_R23` (cas « R23 ») |
| R24 | `TestLeaderboard_R24`, `TestScores_R21` (Léa à 0) |
| R11 | `TestJoin_R11_ConcurrentSamePseudo`, `TestJoin_R11_ConcurrentDistinct`, `TestCreate_R11_ConcurrentCodesUnique` (lancés avec `-race`) |
| Sécurité : bonne réponse cachée | `TestRevealedAnswer`, `TestScores_R21_HiddenWhileOpen`, `TestAnswerHiddenUntilClosed` |
| HTTP : codes et pages d'erreur | `TestJoin_HTTP`, `TestHostRoutes_R14`, `TestStart_R13_HTTP`, `TestAnswer_HTTP`, `TestLeaderboard_HTTP`, `TestPlayView_Forbidden` |
| Sécurité : XSS et cookies | `TestPseudoIsEscaped`, `TestCreateGame_R1_R3_R4`, `TestJoin_HTTP` (HttpOnly) |
| Quiz par PDF | `TestGenerate_Request`, `TestGenerate_Questions`, `TestGenerate_Errors`, `TestHome_PDFForm`, `TestCreateFromPDF_*` |
| B1 chrono | `TestTimer_B1_*`, `TestWith_B1_TimerTicks`, `TestTimerDisplay_B1` |
| B2 actualisation | `TestVersion_B2*`, `TestStageVersion_B2`, `TestVersionEndpoint_B2` |
| H1 historique | `TestQuizzes_H1`, `TestGames_H1`, `TestOwnerCookie_H1`, `TestHistory_H1_H3`, `TestQuizLibrary_H1`, `TestBadOwner`, `TestCorruptedFile`, `TestConcurrentSaves` |
| H2 relecture | `TestSetQuestions_H2`, `TestQuestions_H2`, `TestUpdateQuiz_H2`, `TestEditQuestions_H2` |
| H3 détail / CSV | `TestReport_H3`, `TestHistory_H1_H3`, `TestHistoryCSV_H3` |
| Limite de coût / nettoyage | `TestRateLimit_C1`, `TestPrune` |
