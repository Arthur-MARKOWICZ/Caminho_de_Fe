import type { components } from '@/api/schema'

export type Catalog = components['schemas']['Catalog']
export type CatalogCourse = components['schemas']['CatalogCourse']
export type CatalogLesson = components['schemas']['CatalogLesson']
export type CatalogModule = components['schemas']['CatalogModule']
export type CatalogTrail = components['schemas']['CatalogTrail']
export type Lesson = components['schemas']['Lesson']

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
