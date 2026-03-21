import { create } from "zustand"
import type { Org, Session, User } from "@/lib/auth/types"
import {
  getSession,
  mockLogin,
  mockLogout,
  updateSession,
} from "@/lib/auth/mock-provider"

interface AuthState {
  user: User | null
  session: Session | null
  isAuthenticated: boolean
  login: (email: string) => void
  logout: () => void
  switchOrg: (org: Org) => void
  hydrate: () => void
}

export const useAuthStore = create<AuthState>((set, get) => ({
  user: null,
  session: null,
  isAuthenticated: false,

  login: (email: string) => {
    const session = mockLogin(email)
    set({
      user: session.user,
      session,
      isAuthenticated: true,
    })
  },

  logout: () => {
    mockLogout()
    set({
      user: null,
      session: null,
      isAuthenticated: false,
    })
  },

  switchOrg: (org: Org) => {
    const { session } = get()
    if (!session) return

    const updatedUser = { ...session.user, currentOrg: org }
    const updatedSession = { ...session, user: updatedUser }
    updateSession(updatedSession)
    set({
      user: updatedUser,
      session: updatedSession,
    })
  },

  hydrate: () => {
    const session = getSession()
    if (session) {
      set({
        user: session.user,
        session,
        isAuthenticated: true,
      })
    } else {
      set({
        user: null,
        session: null,
        isAuthenticated: false,
      })
    }
  },
}))
