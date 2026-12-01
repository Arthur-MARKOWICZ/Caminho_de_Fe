import { HttpError } from '@/lib/api'

// shouldRetry is the default query retry rule: no retry on 4xx, else up to 2.
export function shouldRetry(failureCount: number, error: unknown): boolean {
  if (error instanceof HttpError && error.status >= 400 && error.status < 500) {
    return false
  }
  return failureCount < 2
}

// errorMessage words a failed load in pt-BR by failure kind.
export function errorMessage(error: unknown): string {
  if (error instanceof HttpError) {
    if (error.status === 429) {
      return 'Muitas tentativas em pouco tempo. Aguarde um instante e tente de novo.'
    }
    if (error.status >= 500) {
      return 'O servidor teve um problema. Tente de novo em instantes.'
    }
  }
  return 'Não foi possível conectar. Confira sua conexão e tente de novo.'
}
