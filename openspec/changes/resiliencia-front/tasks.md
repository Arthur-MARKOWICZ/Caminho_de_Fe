# Tasks

## 1. Failure wording and retry policy

- [x] 1.1 Add `web/src/lib/errors.ts` with `shouldRetry` (no retry on 4xx, at most 2 retries) and `errorMessage` (429, 5xx, network/other, in pt-BR); verify `errors.test.ts` covers each branch and passes with `pnpm --dir web test`
- [x] 1.2 Add `web/src/lib/queryClient.ts` (`createQueryClient()` with `shouldRetry` as the default `retry`), use it in `main.tsx`, and delete the four per-page `retry` copies in Timeline, Library, Lesson, and Quiz pages; verify existing page tests still pass and `grep -rn "isNotFoundError(error) && failureCount" web/src` finds nothing
- [x] 1.3 Give `ErrorState` an optional `error` prop that shows `errorMessage(error)` when no children are given, drop "API local" from its default text, and pass `error` from the callers that render a query error; verify a `shell.test.tsx` case renders each message kind and an API-500 page test shows the server-failure message with "Tentar de novo"

## 2. Error boundary

- [x] 2.1 Add `web/src/components/ErrorBoundary.tsx` showing `ErrorState` with "Tentar de novo" (resets its state), and reloading once on a dynamic-import failure (10 s guard in `sessionStorage`); verify `ErrorBoundary.test.tsx` covers a throwing child, retry recovering, first chunk error reloading (stubbed `location.reload`), and second chunk error showing the error without reloading
- [x] 2.2 Wrap the app in `main.tsx` and `<Routes>` in `App.tsx` (keyed by `location.pathname`) with the boundary; verify a test that a throwing route keeps the header and that navigating to another route renders it normally

## 3. Final check

- [x] 3.1 Run `pnpm --dir web test`, `pnpm --dir web lint`, and `pnpm --dir web build`; verify all pass, and `openspec validate resiliencia-front --strict` stays valid

## Workflow follow-up

- Archive the change after review.
