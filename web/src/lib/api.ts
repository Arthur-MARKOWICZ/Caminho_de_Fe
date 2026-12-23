import type { components } from '@/api/schema'

export type Catalog = components['schemas']['Catalog']
export type CatalogCourse = components['schemas']['CatalogCourse']
export type CatalogLesson = components['schemas']['CatalogLesson']
export type CatalogModule = components['schemas']['CatalogModule']
export type CatalogTrail = components['schemas']['CatalogTrail']
export type Lesson = components['schemas']['Lesson']
export type Editorial = components['schemas']['Editorial']
export type Reference = components['schemas']['Reference']
export type ActivityPath = components['schemas']['ActivityPath']
export type Progress = components['schemas']['Progress']
export type ProgressCourse = components['schemas']['ProgressCourse']
export type ProgressModule = components['schemas']['ProgressModule']
export type ProgressTrail = components['schemas']['ProgressTrail']
export type Quiz = components['schemas']['Quiz']
export type QuizAnswer = components['schemas']['QuizAnswer']
export type QuizAttempt = components['schemas']['QuizAttempt']
export type QuizAttemptHistory = components['schemas']['QuizAttemptHistory']
export type QuizAttemptResult = components['schemas']['QuizAttemptResult']
export type QuizProgress = components['schemas']['QuizProgress']
export type Library = components['schemas']['Library']
export type LibraryCategory = components['schemas']['LibraryCategory']
export type LibraryEntry = components['schemas']['LibraryEntry']
export type LibraryEntrySummary = components['schemas']['LibraryEntrySummary']
export type Glossary = components['schemas']['Glossary']
export type GlossaryTerm = components['schemas']['GlossaryTerm']
export type Timeline = components['schemas']['Timeline']
export type TimelineEvent = components['schemas']['TimelineEvent']
export type TimelineEventSummary = components['schemas']['TimelineEventSummary']
export type Prayer = components['schemas']['Prayer']
export type PrayerList = components['schemas']['PrayerList']
export type PrayerSummary = components['schemas']['PrayerSummary']
export type Saint = components['schemas']['Saint']
export type SaintList = components['schemas']['SaintList']
export type SaintSummary = components['schemas']['SaintSummary']
export type Virtue = components['schemas']['Virtue']
export type VirtueList = components['schemas']['VirtueList']
export type VirtueSummary = components['schemas']['VirtueSummary']
export type Sin = components['schemas']['Sin']
export type SinList = components['schemas']['SinList']
export type Devotion = components['schemas']['Devotion']
export type DevotionList = components['schemas']['DevotionList']
export type DevotionStep = components['schemas']['DevotionStep']
export type Mystery = components['schemas']['Mystery']
export type MysteryGroup = components['schemas']['MysteryGroup']
export type Favorite = components['schemas']['Favorite']
export type FavoriteKind = components['schemas']['FavoriteKind']
export type FavoriteList = components['schemas']['FavoriteList']
export type Account = components['schemas']['Account']
export type Credentials = components['schemas']['Credentials']
export type AdminAccount = components['schemas']['AdminAccount']
export type AdminAccountPage = components['schemas']['AdminAccountPage']
export type AuditEntry = components['schemas']['AuditEntry']
export type AuditPage = components['schemas']['AuditPage']
export type ReportSubmission = components['schemas']['ReportSubmission']
export type ReportKind = ReportSubmission['kind']
export type SearchResults = components['schemas']['SearchResults']
export type SearchResultKind = components['schemas']['SearchResultKind']
export type XPProgress = components['schemas']['XPProgress']

export class HttpError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'HttpError'
    this.status = status
  }
}

type AuthRequiredListener = () => void

const authRequiredListeners = new Set<AuthRequiredListener>()

// onAuthRequired registers a listener for the single handling of the 401
// `auth_required` answer: the session is gone, so the app drops its state.
export function onAuthRequired(listener: AuthRequiredListener): () => void {
  authRequiredListeners.add(listener)
  return () => {
    authRequiredListeners.delete(listener)
  }
}

// apiFetch is the one door to the API. It sends the session cookie and, on
// 401 `auth_required`, tells the listeners once, whatever the endpoint.
export async function apiFetch(input: string, init?: RequestInit): Promise<Response> {
  const response = await fetch(input, { credentials: 'same-origin', ...init })
  if (response.status === 401 && (await isAuthRequired(response))) {
    for (const listener of [...authRequiredListeners]) {
      listener()
    }
  }
  return response
}

async function isAuthRequired(response: Response): Promise<boolean> {
  try {
    const body = (await response.clone().json()) as { error?: unknown }
    return body.error === 'auth_required'
  } catch {
    return false
  }
}

export function isAuthRequiredError(error: unknown): boolean {
  return error instanceof HttpError && error.status === 401
}

// errorCode reads the snake_case code of an error response, or ''.
export async function errorCode(response: Response): Promise<string> {
  try {
    const body = (await response.json()) as { error?: unknown }
    return typeof body.error === 'string' ? body.error : ''
  } catch {
    return ''
  }
}

// fetchMe returns the account of the current session, or null without one.
export async function fetchMe(): Promise<Account | null> {
  const response = await fetch('/api/v1/auth/me', { credentials: 'same-origin' })
  if (response.status === 401) {
    return null
  }
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load session: ${response.status}`)
  }
  return (await response.json()) as Account
}

export class AuthError extends HttpError {
  readonly code: string

  constructor(status: number, code: string) {
    super(status, `auth failed: ${status} ${code}`)
    this.name = 'AuthError'
    this.code = code
  }
}

async function postCredentials(path: string, credentials: Credentials): Promise<Account> {
  const response = await fetch(path, {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(credentials),
  })
  if (!response.ok) {
    throw new AuthError(response.status, await errorCode(response))
  }
  return (await response.json()) as Account
}

export function registerLearner(credentials: Credentials): Promise<Account> {
  return postCredentials('/api/v1/auth/register', credentials)
}

export function loginLearner(credentials: Credentials): Promise<Account> {
  return postCredentials('/api/v1/auth/login', credentials)
}

export async function logoutLearner(): Promise<void> {
  const response = await fetch('/api/v1/auth/logout', { method: 'POST', credentials: 'same-origin' })
  // 401 means the session was already gone, which is what logout wants.
  if (!response.ok && response.status !== 401) {
    throw new HttpError(response.status, `failed to log out: ${response.status}`)
  }
}

export function isNotFoundError(error: unknown): boolean {
  return error instanceof HttpError && error.status === 404
}

export function isQuizRequiredError(error: unknown): boolean {
  return error instanceof HttpError && error.status === 409
}

export async function fetchCatalog(): Promise<Catalog> {
  const response = await apiFetch('/api/v1/catalog')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load catalog: ${response.status}`)
  }
  return (await response.json()) as Catalog
}

export async function fetchLesson(id: string): Promise<Lesson> {
  const response = await apiFetch(`/api/v1/lessons/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load lesson ${id}: ${response.status}`)
  }
  return (await response.json()) as Lesson
}

export async function fetchProgress(): Promise<Progress> {
  const response = await apiFetch('/api/v1/progress')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load progress: ${response.status}`)
  }
  return (await response.json()) as Progress
}

export async function completeLesson(id: string): Promise<void> {
  const response = await apiFetch(`/api/v1/lessons/${encodeURIComponent(id)}/complete`, {
    method: 'POST',
  })
  if (!response.ok) {
    throw new HttpError(response.status, `failed to complete lesson ${id}: ${response.status}`)
  }
}

export async function putActivity(path: ActivityPath): Promise<void> {
  const response = await apiFetch('/api/v1/activity', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(path),
  })
  if (!response.ok) {
    throw new HttpError(response.status, `failed to record activity: ${response.status}`)
  }
}

export async function fetchQuiz(id: string): Promise<Quiz> {
  const response = await apiFetch(`/api/v1/quizzes/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load quiz ${id}: ${response.status}`)
  }
  return (await response.json()) as Quiz
}

export async function submitQuizAttempt(
  id: string,
  answers: QuizAnswer[],
): Promise<QuizAttemptResult> {
  const response = await apiFetch(`/api/v1/quizzes/${encodeURIComponent(id)}/attempts`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ answers }),
  })
  if (!response.ok) {
    throw new HttpError(response.status, `failed to submit quiz ${id}: ${response.status}`)
  }
  return (await response.json()) as QuizAttemptResult
}

export async function fetchQuizAttempts(id: string): Promise<QuizAttemptHistory> {
  const response = await apiFetch(`/api/v1/quizzes/${encodeURIComponent(id)}/attempts`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load attempts of quiz ${id}: ${response.status}`)
  }
  return (await response.json()) as QuizAttemptHistory
}

export async function fetchLibrary(): Promise<Library> {
  const response = await apiFetch('/api/v1/library')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load library: ${response.status}`)
  }
  return (await response.json()) as Library
}

export async function fetchLibraryEntry(id: string): Promise<LibraryEntry> {
  const response = await apiFetch(`/api/v1/library/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load library entry ${id}: ${response.status}`)
  }
  return (await response.json()) as LibraryEntry
}

export async function fetchGlossary(): Promise<Glossary> {
  const response = await apiFetch('/api/v1/glossary')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load glossary: ${response.status}`)
  }
  return (await response.json()) as Glossary
}

export async function fetchTimeline(): Promise<Timeline> {
  const response = await apiFetch('/api/v1/timeline')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load timeline: ${response.status}`)
  }
  return (await response.json()) as Timeline
}

export async function fetchTimelineEvent(id: string): Promise<TimelineEvent> {
  const response = await apiFetch(`/api/v1/timeline/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load timeline event ${id}: ${response.status}`)
  }
  return (await response.json()) as TimelineEvent
}

export async function fetchPrayers(): Promise<PrayerList> {
  const response = await apiFetch('/api/v1/prayers')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load prayers: ${response.status}`)
  }
  return (await response.json()) as PrayerList
}

export async function fetchPrayer(id: string): Promise<Prayer> {
  const response = await apiFetch(`/api/v1/prayers/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load prayer ${id}: ${response.status}`)
  }
  return (await response.json()) as Prayer
}

export async function fetchSaints(): Promise<SaintList> {
  const response = await apiFetch('/api/v1/saints')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load saints: ${response.status}`)
  }
  return (await response.json()) as SaintList
}

export async function fetchSaint(id: string): Promise<Saint> {
  const response = await apiFetch(`/api/v1/saints/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load saint ${id}: ${response.status}`)
  }
  return (await response.json()) as Saint
}

export async function fetchVirtues(): Promise<VirtueList> {
  const response = await apiFetch('/api/v1/virtues')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load virtues: ${response.status}`)
  }
  return (await response.json()) as VirtueList
}

export async function fetchVirtue(id: string): Promise<Virtue> {
  const response = await apiFetch(`/api/v1/virtues/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load virtue ${id}: ${response.status}`)
  }
  return (await response.json()) as Virtue
}

export async function fetchSins(): Promise<SinList> {
  const response = await apiFetch('/api/v1/sins')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load sins: ${response.status}`)
  }
  return (await response.json()) as SinList
}

export async function fetchSin(id: string): Promise<Sin> {
  const response = await apiFetch(`/api/v1/sins/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load sin ${id}: ${response.status}`)
  }
  return (await response.json()) as Sin
}

export async function fetchDevotions(): Promise<DevotionList> {
  const response = await apiFetch('/api/v1/devotions')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load devotions: ${response.status}`)
  }
  return (await response.json()) as DevotionList
}

export async function fetchDevotion(id: string): Promise<Devotion> {
  const response = await apiFetch(`/api/v1/devotions/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load devotion ${id}: ${response.status}`)
  }
  return (await response.json()) as Devotion
}

export async function fetchFavorites(): Promise<FavoriteList> {
  const response = await apiFetch('/api/v1/favorites')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load favorites: ${response.status}`)
  }
  return (await response.json()) as FavoriteList
}

function favoriteUrl(kind: FavoriteKind, id: string): string {
  return `/api/v1/favorites/${kind}/${encodeURIComponent(id)}`
}

export async function addFavorite(kind: FavoriteKind, id: string): Promise<void> {
  const response = await apiFetch(favoriteUrl(kind, id), { method: 'PUT' })
  if (!response.ok) {
    throw new HttpError(response.status, `failed to favorite ${kind}/${id}: ${response.status}`)
  }
}

export async function removeFavorite(kind: FavoriteKind, id: string): Promise<void> {
  const response = await apiFetch(favoriteUrl(kind, id), { method: 'DELETE' })
  if (!response.ok) {
    throw new HttpError(response.status, `failed to unfavorite ${kind}/${id}: ${response.status}`)
  }
}

// submitReport sends a content problem report; the API answers 201 without body.
export async function submitReport(report: ReportSubmission): Promise<void> {
  const response = await apiFetch('/api/v1/reports', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(report),
  })
  if (!response.ok) {
    throw new HttpError(response.status, `failed to submit report: ${response.status}`)
  }
}

export async function fetchSearch(q: string): Promise<SearchResults> {
  const response = await apiFetch(`/api/v1/search?${new URLSearchParams({ q })}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to search: ${response.status}`)
  }
  return (await response.json()) as SearchResults
}
