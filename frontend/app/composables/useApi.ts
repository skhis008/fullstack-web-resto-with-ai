export const useApi = () => {
  const config = useRuntimeConfig()
  const baseURL = config.public.apiBase

  const getToken = () => (import.meta.client ? localStorage.getItem('resto_token') || '' : '')

  const apiFetch = async <T>(path: string, options: any = {}): Promise<T> => {
    const token = getToken()
    return await $fetch<T>(`${baseURL}${path}`, {
      ...options,
      headers: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(options.headers || {}),
      },
      onResponseError({ response }) {
        if (response.status === 401 && import.meta.client) {
          localStorage.removeItem('resto_token')
          localStorage.removeItem('resto_user')
        }
      },
    })
  }

  return { baseURL, apiFetch, getToken }
}
