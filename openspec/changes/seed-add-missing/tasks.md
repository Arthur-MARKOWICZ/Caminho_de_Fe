# Tasks

## 1. Store: add missing documents

- [x] 1.1 Add `AddMissing(ctx, dir)` to `backend/internal/contentstore/store.go`: validate the package as `Seed` does, then in one transaction insert and publish (origin `seed`) a document only when no item has its path, leave every existing item untouched, validate the resulting published set with the package validation the admin publish and unpublish also run before committing, and return a report with added and already-existing counts; verify `store_test.go` cases: new document added, edited item kept, unpublished item kept, item absent from the package stays published, second run adds nothing, empty database acts as the first seed, a new document that breaks a rule against the database content writes nothing

## 2. Command

- [x] 2.1 Add the `--add-missing` flag to `content seed` in `backend/cmd/server/main.go`, mutually exclusive with `--replace`, print the report (added and already existing), and update the usage text; verify `cmd/server` tests: the flag works against a test database, both flags together exit non-zero and write nothing, and a seed without either flag on a database with content still refuses

## 3. Deploy and docs

- [x] 3.1 Add the import step to `.github/workflows/deploy.yml` inside the SSH script, after `pull` and before `up -d` (`docker compose -f compose.prod.yaml --env-file "<env>" run --rm app content seed --add-missing --dir /app/content`), under the existing `set -euo pipefail`; verify the workflow file parses (YAML check and `actionlint` if available), the step order is pull, import, up, and that the script text passes `bash -n`
- [x] 3.2 Update `docs/deploy.md` (the seed step: add-missing runs on every deploy, `--replace` only for edits to existing documents) and the seed rows in `README.md`; verify the documented commands match the flags and the workflow step

## 4. Integration

- [x] 4.1 Run `go vet ./backend/...` and `go test ./backend/...` with the test database, and `openspec validate seed-add-missing --strict`; verify everything passes
- [ ] 4.2 After the merge, follow the production deploy: the import step logs the added count, the deploy and `/healthz` succeed, and `GET /api/v1/prayers` on the public host returns the seven prayers; verify with the workflow run and the public request

## Workflow follow-up

- Archive the change after the production deploy is confirmed.
