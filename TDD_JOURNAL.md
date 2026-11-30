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

## Tableau règle → tests
| Règle | Tests |
|---|---|
| R1 | `TestNewCode_R1_FixedBytes`, `TestCodeAlphabet_R1_NoAmbiguousChars`, `TestNewCode_R1_CryptoRand`, `TestNewCode_R1_SourceFails` |
| R2 | `TestUniqueCode_R2`, `TestUniqueCode_R2_SourceFails` |
