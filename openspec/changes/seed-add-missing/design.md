# Design

## Context

See `proposal.md` for the motivation. Observed in the code:
- `contentstore.Seed` imports into an empty store; `Replace` makes the published content equal to the package (new version for changed text, new items, and `unpublish` for items no longer in the package). Both read the package with `readPackage`, which validates the package directory alone.
- The admin publish flow validates the whole published set before committing: `Tx.PublishedFS` returns the package as the transaction sees it, so validating it before the commit validates the candidate (`contentstore/publish.go`).
- `deploy.yml` runs, over SSH on the VPS: login to GHCR, `docker compose pull`, `docker compose up -d`, then a public `/healthz` smoke. The image tag is the commit SHA, so every deploy recreates the app container, which reads the database at start.
- `docker compose run --rm app content seed ...` already works on the VPS (documented in `docs/deploy.md`), and `app` depends on a healthy `postgres`.
- The active change `deploy-vps-e-ci` owns a `production-deploy` capability that is not archived yet, so this change puts the deploy requirement in `content-store`.

## Goals / Non-Goals

**Goals:**
- New package documents reach production with the deploy, with no manual step.
- Nothing already in the database is touched, so admin edits and admin-created content are safe.
- A bad import fails the deploy before any running container is replaced.

**Non-Goals:**
- Propagating edits of existing documents or removals (`--replace` or the admin stay for that).
- Changing the CMS publish flow or adding a review step for imported items.

## Decisions

### 1. A flag on `content seed`, not a new command

`--add-missing` sits next to `--replace`, shares `--dir` and the database flags, and the two are mutually exclusive. A new top-level command would duplicate the flag plumbing for a variation of the same operation.

### 2. Add by path, never touch what exists

For each document, if no item has that path, insert the item and publish one version with origin `seed`; otherwise skip it, whatever its state (published, unpublished, edited). Alternatives: comparing text like `Replace` (overwrites admin edits), or skipping only published items (would republish items an admin unpublished on purpose). Path existence is the simplest rule that cannot undo an admin decision.

### 3. Validate the result, not only the package

Validating the package directory alone is not enough: a new document may relate to a term whose database version differs from the file. After the inserts, in the same transaction, the published set (`PublishedFS`) is validated with the package validation (`ValidatePackage`) that the admin publish and unpublish also run; the per-document publish criteria are not applied, because the repository package must already be fully published and the test fixtures are drafts; a failure rolls back and exits non-zero. The package is validated first, as `Seed` does, so an invalid package fails before any write.

### 4. Run it in the deploy before `up -d`

The step is `docker compose -f compose.prod.yaml --env-file <env> run --rm app content seed --add-missing --dir /app/content`, after `pull` and before `up -d`, inside the existing `set -euo pipefail` script. The new image's binary and content are used, the old containers are still serving while it runs, and a failure aborts before they are replaced. No `SIGHUP` is needed because the new image recreates the app container. If a deploy is re-run for an image already running, nothing new exists to import.

### 5. Imported items skip the admin review flow

Items added by the deploy are published directly, as in the original seed. Their review happened in the pull request, and the repository package must be fully published (existing check in `editorial-metadata`). The admin can unpublish an item afterwards, and the deploy will not republish it.

## Risks / Trade-offs

- [The first deploy after merging publishes every missing document, including the seven prayers whose transcription is still pending author review] → Known and accepted by the author before this change; the admin can unpublish a prayer, and the deploy leaves it unpublished.
- [A corrected document in the repository never reaches production by itself] → Documented: use `content seed --replace` or the admin for edits to existing documents.
- [An import failure blocks all deploys until fixed] → That is the intent (never serve a package the runtime would refuse); the error names the problem, and `workflow_dispatch` can re-run the deploy after the fix.
- [The import runs against production data from CI] → It only inserts new rows inside one transaction and is idempotent; no secret is added (the env file already lives on the VPS).

## Migration Plan

No database migration. Order: merge, CI passes on `main`, the deploy imports the missing documents, then starts the new image. Rollback: revert the commit; items already imported stay (they can be unpublished in the admin).

## Open Questions

None.
