# Proposal

## Why

Production keeps its content in PostgreSQL, so deploying a new image does not bring new files from `content/`: someone has to run `content seed --replace` on the VPS by hand. The first time this showed up was the prayers section, which deployed fine and served an empty list. `--replace` cannot simply run on every deploy, because it makes the repository the source of truth: it overwrites versions edited in the admin and unpublishes items that exist only in the database.

## What Changes

- New flag `content seed --add-missing`: validates the package, then adds and publishes only the documents whose path has no item in the database, in one transaction. It never changes, republishes or unpublishes an existing item. It reports how many items were added and how many already existed.
- The flag cannot be combined with `--replace`. On an empty database it behaves as the first seed.
- The result must still satisfy the package rules: if adding the new documents would break a rule against the content already in the database (for example a broken related item), nothing is written and the command fails.
- The deploy workflow runs it on the VPS with the new image, after pulling and before starting the new containers; a failing import stops the deploy before anything is replaced.
- Docs: `docs/deploy.md` and `README.md` describe the new flag and when `--replace` is still needed (changes to documents that already exist in production).

Out of scope: propagating edits of existing documents automatically (still `--replace` or the admin), reloading content by `SIGHUP` after the deploy (the container is recreated by the new image), removing items.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `content-store`: the seed command gains the add-missing mode, the refusal scenario names both flags, and the production deploy imports new package documents before starting the new version.

## Impact

- Backend: `backend/internal/contentstore/store.go` (new `AddMissing`), `backend/cmd/server/main.go` (flag, usage text), with tests in `contentstore` and `cmd/server`.
- Deploy: `.github/workflows/deploy.yml` (new step over SSH), `docs/deploy.md`, `README.md`.
- No database migration and no contract change.
- The first deploy after this change publishes in production every package document that is missing there; today that is the seven prayers of `lista-oracoes`.
