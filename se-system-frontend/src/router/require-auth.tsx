import { useQuery } from '@tanstack/react-query'
import { Navigate, Outlet, useLocation } from 'react-router-dom'

import { getSessionUser } from '../services/auth'
import { useAuthStore } from '../stores/auth-store'

export function RequireAuth() {
  const location = useLocation()
  const accessToken = useAuthStore((state) => state.accessToken)

  useQuery({
    queryKey: ['auth', 'session'],
    queryFn: async () => {
      const currentUser = await getSessionUser()
      useAuthStore.getState().updateUser(currentUser)
      return currentUser
    },
    enabled: Boolean(accessToken),
    staleTime: 30_000,
    refetchInterval: 30_000,
    refetchOnMount: 'always',
    refetchOnWindowFocus: 'always',
    retry: false,
  })

  if (!accessToken) {
    return (
      <Navigate
        to="/login"
        replace
        state={{ from: `${location.pathname}${location.search}${location.hash}` }}
      />
    )
  }

  return <Outlet />
}
