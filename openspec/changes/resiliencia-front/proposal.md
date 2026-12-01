# Proposal

## Why

Issue 27 (front resilience): if the API fails, the connection drops, a component throws, or a deploy removes old hashed assets, the visitor today gets a blank screen or an inconsistent error. The SPA has no error boundary, and each page repeats its own `retry` rule and English error text.

## What Changes

- An error boundary at the app root and around the routed content, showing the existing error state with a "Tentar de novo" button; it resets when the route changes.
- Default retry policy on the query client (limited, none on 4xx) replacing the per-page copies.
- One pt-BR message per failure kind (network down, 429, 5xx), used by the error state in place of "API local" wording.
- A failed dynamic import (stale asset after a deploy) reloads the page once; a second failure shows the error state.
- Vitest coverage for the boundary and for an API answering 500.

Out of scope: handling of 413, migrating to a data router (`errorElement`), reading `Retry-After`.

## Capabilities

### New Capabilities

### Modified Capabilities
- `local-web-app`: adds requirements for rendering failures, load failures, and stale assets after a deploy.

## Impact

- `web/src/main.tsx`, `web/src/App.tsx`, `web/src/components/ErrorState.tsx`, `web/src/lib/api.ts`, and the pages that set their own `retry` (Timeline, Library, Lesson, Quiz).
- New boundary component and its tests; no backend, API contract, or dependency changes.
