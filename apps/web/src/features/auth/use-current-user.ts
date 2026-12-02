import { useQuery } from '@tanstack/react-query'
import { fetchCurrentUser } from './api'
import type { CurrentUser } from './types'

export const CURRENT_USER_QUERY_KEY = ['auth', 'me'] as const

export function useCurrentUser(): {
  user: CurrentUser | null | undefined
  isLoading: boolean
  isError: boolean
  refetch: () => void
} {
  const query = useQuery({
    queryKey: CURRENT_USER_QUERY_KEY,
    queryFn: fetchCurrentUser,
    retry: false,
    staleTime: 60_000,
  })

  return {
    user: query.data,
    isLoading: query.isLoading,
    isError: query.isError,
    refetch: () => {
      void query.refetch()
    },
  }
}
