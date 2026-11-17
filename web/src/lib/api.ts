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
export type Favorite = components['schemas']['Favorite']
export type FavoriteKind = components['schemas']['FavoriteKind']
export type FavoriteList = components['schemas']['FavoriteList']
export type XPProgress = components['schemas']['XPProgress']

export class HttpError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'HttpError'
    this.status = status
  }
}

export function isNotFoundError(error: unknown): boolean {
  return error instanceof HttpError && error.status === 404
}

export function isQuizRequiredError(error: unknown): boolean {
  return error instanceof HttpError && error.status === 409
}

export async function fetchCatalog(): Promise<Catalog> {
  const response = await fetch('/api/v1/catalog')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load catalog: ${response.status}`)
  }
  return (await response.json()) as Catalog
}

export async function fetchLesson(id: string): Promise<Lesson> {
  const response = await fetch(`/api/v1/lessons/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load lesson ${id}: ${response.status}`)
  }
  return (await response.json()) as Lesson
}

export async function fetchProgress(): Promise<Progress> {
  const response = await fetch('/api/v1/progress')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load progress: ${response.status}`)
  }
  return (await response.json()) as Progress
}

export async function completeLesson(id: string): Promise<void> {
  const response = await fetch(`/api/v1/lessons/${encodeURIComponent(id)}/complete`, {
    method: 'POST',
  })
  if (!response.ok) {
    throw new HttpError(response.status, `failed to complete lesson ${id}: ${response.status}`)
  }
}

export async function putActivity(path: ActivityPath): Promise<void> {
  const response = await fetch('/api/v1/activity', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(path),
  })
  if (!response.ok) {
    throw new HttpError(response.status, `failed to record activity: ${response.status}`)
  }
}

export async function fetchQuiz(id: string): Promise<Quiz> {
  const response = await fetch(`/api/v1/quizzes/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load quiz ${id}: ${response.status}`)
  }
  return (await response.json()) as Quiz
}

export async function submitQuizAttempt(
  id: string,
  answers: QuizAnswer[],
): Promise<QuizAttemptResult> {
  const response = await fetch(`/api/v1/quizzes/${encodeURIComponent(id)}/attempts`, {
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
  const response = await fetch(`/api/v1/quizzes/${encodeURIComponent(id)}/attempts`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load attempts of quiz ${id}: ${response.status}`)
  }
  return (await response.json()) as QuizAttemptHistory
}

export async function fetchLibrary(): Promise<Library> {
  const response = await fetch('/api/v1/library')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load library: ${response.status}`)
  }
  return (await response.json()) as Library
}

export async function fetchLibraryEntry(id: string): Promise<LibraryEntry> {
  const response = await fetch(`/api/v1/library/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load library entry ${id}: ${response.status}`)
  }
  return (await response.json()) as LibraryEntry
}

export async function fetchGlossary(): Promise<Glossary> {
  const response = await fetch('/api/v1/glossary')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load glossary: ${response.status}`)
  }
  return (await response.json()) as Glossary
}

export async function fetchTimeline(): Promise<Timeline> {
  const response = await fetch('/api/v1/timeline')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load timeline: ${response.status}`)
  }
  return (await response.json()) as Timeline
}

export async function fetchTimelineEvent(id: string): Promise<TimelineEvent> {
  const response = await fetch(`/api/v1/timeline/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load timeline event ${id}: ${response.status}`)
  }
  return (await response.json()) as TimelineEvent
}

export async function fetchFavorites(): Promise<FavoriteList> {
  const response = await fetch('/api/v1/favorites')
  if (!response.ok) {
    throw new HttpError(response.status, `failed to load favorites: ${response.status}`)
  }
  return (await response.json()) as FavoriteList
}

function favoriteUrl(kind: FavoriteKind, id: string): string {
  return `/api/v1/favorites/${kind}/${encodeURIComponent(id)}`
}

export async function addFavorite(kind: FavoriteKind, id: string): Promise<void> {
  const response = await fetch(favoriteUrl(kind, id), { method: 'PUT' })
  if (!response.ok) {
    throw new HttpError(response.status, `failed to favorite ${kind}/${id}: ${response.status}`)
  }
}

export async function removeFavorite(kind: FavoriteKind, id: string): Promise<void> {
  const response = await fetch(favoriteUrl(kind, id), { method: 'DELETE' })
  if (!response.ok) {
    throw new HttpError(response.status, `failed to unfavorite ${kind}/${id}: ${response.status}`)
  }
}
