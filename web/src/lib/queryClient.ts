import { QueryClient } from '@tanstack/react-query'

import { shouldRetry } from '@/lib/errors'

export function createQueryClient() {
  return new QueryClient({ defaultOptions: { queries: { retry: shouldRetry } } })
}
