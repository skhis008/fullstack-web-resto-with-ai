import type { User } from '~/types/resto'

export const useAuth = () => {
  const user = useState<User | null>('resto_user', () => null)
  const token = useState<string>('resto_token', () => '')

  const hydrate = () => {
    if (!import.meta.client) return
    const t = localStorage.getItem('resto_token') || ''
    const raw = localStorage.getItem('resto_user')
    token.value = t
    if (raw) {
      try { user.value = JSON.parse(raw) } catch { user.value = null }
    } else {
      user.value = null
    }
  }

  const setAuth = (t: string, u: User) => {
    token.value = t
    user.value = u
    if (import.meta.client) {
      localStorage.setItem('resto_token', t)
      localStorage.setItem('resto_user', JSON.stringify(u))
    }
  }

  const logout = () => {
    token.value = ''
    user.value = null
    if (import.meta.client) {
      localStorage.removeItem('resto_token')
      localStorage.removeItem('resto_user')
    }
  }

  const isLoggedIn = computed(() => !!token.value)

  return { user, token, hydrate, setAuth, logout, isLoggedIn }
}
