export const useApi = () => {
  const config = useRuntimeConfig()
  const baseURL = config.public.apiBase

  const getToken = () => (import.meta.client ? localStorage.getItem('resto_token') || '' : '')

  const handleHttpError = (response: any) => {
    const status = response?.status
    const data = response?._data

    if (status === 401 && import.meta.client) {
      localStorage.removeItem('resto_token')
      localStorage.removeItem('resto_user')
      if (window.location.pathname !== '/login') {
        navigateTo('/login')
      }
    }

    if (status === 429) {
      throw new Error(data?.message || data?.pesan || 'Terlalu banyak permintaan. Tunggu beberapa detik lalu coba lagi.')
    }

    if (status === 403) {
      throw new Error(data?.pesan || data?.message || 'Akses ditolak: akun Anda tidak memiliki izin untuk aksi ini.')
    }

    if (data?.pesan || data?.message) {
      throw new Error(data.pesan || data.message)
    }
  }

  const apiFetch = async <T>(path: string, options: any = {}): Promise<T> => {
    const token = getToken()
    const isFormData = options.body instanceof FormData

    return await $fetch<T>(`${baseURL}${path}`, {
      ...options,
      headers: {
        ...(!isFormData ? { 'Content-Type': 'application/json' } : {}),
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(options.headers || {}),
      },
      onResponseError({ response }) {
        handleHttpError(response)
      },
    })
  }

  const apiFetchBlobUrl = async (path: string): Promise<string> => {
    const token = getToken()
    const blob = await $fetch<Blob>(`${baseURL}${path}`, {
      responseType: 'blob',
      headers: {
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      onResponseError({ response }) {
        handleHttpError(response)
      },
    })
    return URL.createObjectURL(blob)
  }

  return { baseURL, apiFetch, apiFetchBlobUrl, getToken }
}
