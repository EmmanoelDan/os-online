import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react'
import { api, setUnauthorizedHandler, tokenStore, type AuthResponse, type User } from './api'

interface AuthState {
  user: User | null
  loading: boolean
  /** Aviso para mostrar na tela de login depois de sair (ex.: "Conta excluída"). */
  notice: string
  signIn: (res: AuthResponse) => void
  signOut: (notice?: string) => void
}

const AuthContext = createContext<AuthState | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(() => !!tokenStore.get())
  const [notice, setNotice] = useState('')

  const signOut = useCallback((msg = '') => {
    tokenStore.set(null)
    setUser(null)
    setNotice(msg)
  }, [])

  const signIn = useCallback((res: AuthResponse) => {
    tokenStore.set(res.token)
    setUser(res.user)
    setNotice('')
  }, [])

  useEffect(() => {
    setUnauthorizedHandler(() => signOut('Sua sessão terminou. Entre de novo.'))
    if (!tokenStore.get()) return
    api.me()
      .then(setUser)
      .catch(() => signOut('Sua sessão terminou. Entre de novo.'))
      .finally(() => setLoading(false))
  }, [signOut])

  return <AuthContext.Provider value={{ user, loading, notice, signIn, signOut }}>{children}</AuthContext.Provider>
}

// eslint-disable-next-line react-refresh/only-export-components
export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth fora do AuthProvider')
  return ctx
}
