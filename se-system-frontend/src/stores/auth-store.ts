import { create } from 'zustand'
import { persist } from 'zustand/middleware'

import type { AuthUser, TokenPair } from '../types/api'

interface AuthState {
  accessToken: string | null
  refreshToken: string | null
  user: AuthUser | null
  setSession: (payload: TokenPair & { user: AuthUser }) => void
  updateTokens: (tokens: TokenPair) => void
  updateUser: (user: AuthUser) => void
  clearSession: () => void
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      accessToken: null,
      refreshToken: null,
      user: null,
      setSession: ({ access_token, refresh_token, user }) =>
        set({
          accessToken: access_token,
          refreshToken: refresh_token,
          user,
        }),
      updateTokens: ({ access_token, refresh_token }) =>
        set({
          accessToken: access_token,
          refreshToken: refresh_token,
        }),
      updateUser: (user) =>
        set((state) => ({
          ...state,
          user,
        })),
      clearSession: () =>
        set({
          accessToken: null,
          refreshToken: null,
          user: null,
        }),
    }),
    {
      name: 'smart-home-system-auth',
    },
  ),
)
