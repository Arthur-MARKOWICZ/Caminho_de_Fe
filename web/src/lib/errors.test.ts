import { describe, expect, it } from 'vitest'

import { HttpError } from '@/lib/api'
import { errorMessage, shouldRetry } from '@/lib/errors'

describe('shouldRetry', () => {
  it('never retries 4xx answers', () => {
    expect(shouldRetry(0, new HttpError(404, 'x'))).toBe(false)
    expect(shouldRetry(0, new HttpError(429, 'x'))).toBe(false)
  })

  it('retries 5xx and network errors at most twice', () => {
    expect(shouldRetry(0, new HttpError(500, 'x'))).toBe(true)
    expect(shouldRetry(1, new TypeError('Failed to fetch'))).toBe(true)
    expect(shouldRetry(2, new HttpError(500, 'x'))).toBe(false)
  })
})

describe('errorMessage', () => {
  it('tells rate limit, server, and network failures apart', () => {
    expect(errorMessage(new HttpError(429, 'x'))).toContain('Muitas tentativas')
    expect(errorMessage(new HttpError(503, 'x'))).toContain('servidor')
    expect(errorMessage(new TypeError('Failed to fetch'))).toContain('conexão')
    expect(errorMessage(new HttpError(400, 'x'))).toContain('conexão')
  })
})
