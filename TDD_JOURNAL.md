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

## Tableau règle → tests
| Règle | Tests |
|---|---|
| R1 | `TestNewCode_R1_FixedBytes`, `TestCodeAlphabet_R1_NoAmbiguousChars`, `TestNewCode_R1_CryptoRand`, `TestNewCode_R1_SourceFails` |
