# Design

## Context

The SPA uses `BrowserRouter` with a declarative `<Routes>` tree (`App.tsx`), so React Router's `errorElement` is not available. `main.tsx` builds `new QueryClient()` with no defaults; Timeline, Library, Lesson, and Quiz pages each repeat `retry: !isNotFoundError(error) && failureCount < 2`. `ErrorState` already renders the error (ink, `role="alert"`, optional "Tentar de novo"), but its default text says "API local" and each caller writes its own sentence. `lib/api.ts` throws `HttpError(status, message)` with English messages; a failed `fetch` throws a `TypeError`. `AdminArea` is the only `lazy()` import.

See proposal.md for motivation and specs/local-web-app/spec.md for the behavior.

## Goals / Non-Goals

**Goals:**
- No blank page on a render error, a failed load, or a stale chunk.
- One retry rule and one place for failure wording.

**Non-Goals:**
- No data router, no 413 handling, no `Retry-After`, no error reporting service.
- No change to the 401 `auth_required` flow or to the 404 "not found" screens.

## Decisions

**Class `ErrorBoundary` in `components/ErrorBoundary.tsx`, used twice.** One wraps the app in `main.tsx` (outside `BrowserRouter`, last resort); one wraps `<Routes>` in `App.tsx` with `key={location.pathname}` so navigating clears the error and the header stays usable. Alternative: `createBrowserRouter` + `errorElement` per route; rejected, it rewrites the route tree and the `MemoryRouter`-based tests for no extra user-visible behavior. The fallback is the existing `ErrorState`; "Tentar de novo" resets the boundary state.

**Stale chunk detection in the boundary.** A render error whose message matches a dynamic-import failure (`Failed to fetch dynamically imported module`, `error loading dynamically imported module`, `Importing a module script failed`) triggers `location.reload()` once. The guard is a timestamp in `sessionStorage`: reload only if the last chunk reload was more than 10 s ago, so a truly missing asset ends in the error state instead of a loop. No clearing logic needed. Alternative: Vite's `vite:preloadError` event; rejected because `React.lazy` already surfaces the error to the boundary, and one path is enough.

**`lib/errors.ts` with `shouldRetry` and `errorMessage`.** `shouldRetry(failureCount, error)` is false for `HttpError` with status 400-499 and otherwise allows up to 2 retries; it becomes the `QueryClient` default (`defaultOptions.queries.retry`), and the four per-page copies are deleted. `errorMessage(error)` returns pt-BR text: 429 → wait and try again; status >= 500 → server problem; anything else (including `TypeError` from `fetch`) → check the connection. Queries that set `retry: false` (session, quiz count) keep it. Alternative: a typed error class per kind; rejected, `HttpError.status` already carries the information.

**`ErrorState` takes an optional `error` prop.** When given and no `children`, it shows `errorMessage(error)`; the default text drops "API local". Callers with a query error pass `error`; callers with custom children (e.g. `CatalogQuery`) keep them.

The query client moves to `lib/queryClient.ts` (`createQueryClient()`), so tests build the same defaults; `renderApp` keeps its own client with `retry: false`.

## Risks / Trade-offs

- [Root boundary sits outside the router and the session provider] → its fallback is the plain `ErrorState` with no links or hooks from those providers.
- [Reload on a chunk error hides a real bug whose message matches] → the 10 s guard bounds it to one reload, then the error state shows.
- [Retry on 5xx delays the error by the retry back-off] → 2 retries with TanStack's default back-off is about 3 s; acceptable.
- [Pages passing custom wording] → untouched callers keep their text; only those with a query error get the shared message.
