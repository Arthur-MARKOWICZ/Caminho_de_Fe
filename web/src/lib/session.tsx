import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'

import { fetchMe, onAuthRequired, type Account } from '@/lib/api'

export const sessionKey = ['session'] as const

// Query keys that hold data of the signed-in learner.
const learnerKeys = [['progress'], ['favorites'], ['quiz-attempts']] as const

export type Session =
  | { status: 'loading'; account: null }
  | { status: 'anonymous'; account: null }
  | { status: 'authenticated'; account: Account }

// useSession reads who is signed in from GET /auth/me. A failed lookup
// counts as anonymous: reading content never depends on the session.
export function useSession(): Session {
  const query = useQuery({
    queryKey: sessionKey,
    queryFn: fetchMe,
    retry: false,
    staleTime: Infinity,
  })
  if (query.isPending) {
    return { status: 'loading', account: null }
  }
  if (query.data) {
    return { status: 'authenticated', account: query.data }
  }
  return { status: 'anonymous', account: null }
}

// clearLearnerState forgets the session and everything learned with it.
export function useClearLearnerState(): () => void {
  const queryClient = useQueryClient()
  return () => {
    queryClient.setQueryData(sessionKey, null)
    for (const key of learnerKeys) {
      queryClient.removeQueries({ queryKey: key })
    }
  }
}

// SessionSync is the single handler of 401 `auth_required`: whichever call
// receives it, the session state is cleared and the app falls back to the
// signed-out view.
export function SessionSync() {
  const clear = useClearLearnerState()
  useEffect(() => onAuthRequired(clear))
  return null
}
