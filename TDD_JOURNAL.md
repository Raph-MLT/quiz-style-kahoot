# Journal TDD

## Décisions prises au départ
- Un commit par phase : `test:` (rouge), `feat:` (vert), `refactor:`.
- `questions.json` est à la racine du module (pas dans `quiz/quiz/`).
- Erreurs de R18 : `ErrNoOpenQuestion`, `ErrWrongQuestion`, `ErrInvalidChoice`, `ErrUnknownPlayer`.
- `/next` : si la question est ouverte, il la ferme. Si elle est fermée, il passe à la suivante, ou à `Finished` après la dernière.

## Étape 0 : setup
- Go 1.24.7, module `quiz`, arborescence créée, `git init`.
- Test bidon `TestSetup` (vérifie 1 + 1 = 2) : vert. Sert seulement à prouver que `go test` fonctionne. Il sera supprimé au cycle R1.

## Tableau règle → tests
| Règle | Tests |
|---|---|
