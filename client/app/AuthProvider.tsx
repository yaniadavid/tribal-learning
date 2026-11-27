'use client'

import { LogtoProvider, useLogto } from '@logto/react'
import { createContext, useContext, useEffect, useState } from 'react'

type AuthContextValue = {
  accessToken: string | null
  isAuthenticated: boolean
  signIn: () => void
}

const AuthContext = createContext<AuthContextValue>({ accessToken: null, isAuthenticated: false, signIn: () => undefined })

export const useAuth = () => useContext(AuthContext)

function LogtoSession({ children }: Readonly<{ children: React.ReactNode }>) {
  const { isAuthenticated, getAccessToken, signIn } = useLogto()
  const [accessToken, setAccessToken] = useState<string | null>(null)

  useEffect(() => {
    if (!isAuthenticated) {
      setAccessToken(null)
      return
    }
    getAccessToken(process.env.NEXT_PUBLIC_LOGTO_API_RESOURCE).then(token => setAccessToken(token ?? null)).catch(() => setAccessToken(null))
  }, [getAccessToken, isAuthenticated])

  return <AuthContext.Provider value={{ accessToken, isAuthenticated, signIn: () => signIn(`${window.location.origin}/`) }}>{children}</AuthContext.Provider>
}

export default function AuthProvider({ children }: Readonly<{ children: React.ReactNode }>) {
  const authDisabled = process.env.NEXT_PUBLIC_AUTH_DISABLED === 'true'
  const endpoint = process.env.NEXT_PUBLIC_LOGTO_ENDPOINT
  const appId = process.env.NEXT_PUBLIC_LOGTO_APP_ID

  if (authDisabled || !endpoint || !appId) return <AuthContext.Provider value={{ accessToken: 'dev-token', isAuthenticated: true, signIn: () => undefined }}>{children}</AuthContext.Provider>

  return <LogtoProvider config={{ endpoint, appId }}><LogtoSession>{children}</LogtoSession></LogtoProvider>
}
