import type { components } from '@/api/schema'

export type Catalog = components['schemas']['Catalog']
export type CatalogCourse = components['schemas']['CatalogCourse']
export type CatalogLesson = components['schemas']['CatalogLesson']
export type CatalogModule = components['schemas']['CatalogModule']
export type CatalogTrail = components['schemas']['CatalogTrail']
export type Lesson = components['schemas']['Lesson']
export type ActivityPath = components['schemas']['ActivityPath']
export type Progress = components['schemas']['Progress']
export type ProgressCourse = components['schemas']['ProgressCourse']
export type ProgressModule = components['schemas']['ProgressModule']
export type ProgressTrail = components['schemas']['ProgressTrail']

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
