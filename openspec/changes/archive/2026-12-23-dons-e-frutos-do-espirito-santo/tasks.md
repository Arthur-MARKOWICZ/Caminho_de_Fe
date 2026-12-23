# Tasks

## 1. Package check first

- [x] 1.1 In `backend/internal/contentruntime/package_mvp_test.go` add a check for the eight `dons` entries and twelve `frutos` entries (published, editorial responsible, at least one reference, gifts relating to `glossary:crisma`, lesson `confirmacao` relating to `library:dons-e-virtudes`) and a negative test that removes one gift; verify it fails now, naming the missing entries

## 2. Sources and content

- [x] 2.1 Create `docs/dons-fontes.md` with the method (approved sources only, own words, Bible by reference, project prayers labelled as suggestions) and, with `pesquisa-fontes`, record what supports each gift and fruit; verify every gift and fruit has at least one approved source
- [x] 2.2 Add `dons` and `frutos` to `content/library/categorias.yaml` and write `dons-e-virtudes` and the seven gift entries; verify each has the sections of design Decision 3
- [x] 2.3 Write the twelve fruit entries; verify names and order match CIC §1832 on vatican.va
- [x] 2.4 Add `library:dons-e-virtudes` to `content/lessons/confirmacao.md`; verify the check of 1.1 and `go test ./backend/...` pass
- [x] 2.5 Review the twenty entries with the `editorial` skill (doctrine apart from suggestion, no copied text) and record a note per entry in `docs/dons-fontes.md`

## 3. Verification

- [x] 3.1 Run the app and check: Biblioteca filters "Dons" and "Frutos" on web and Android, one entry of each, search for "fortaleza", the link from the lesson and from a gift to the glossary; verify with screenshots

## 4. Rollout

- [ ] 4.1 Before merging, add the two categories in the production admin and publish (done by the author); verify the public library lists them
- [ ] 4.2 After the deploy, add the related item to the lesson in the production admin; verify the lesson shows it
